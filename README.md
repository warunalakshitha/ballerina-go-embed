# ballerina-go-embed

Call Ballerina code from Go, call Go back from Ballerina, and ship both as
**one executable**.

```
$ ./bin/calc
[go] calling Ballerina
[bal] calculate(3, 4)
[go] scale(5) called from Ballerina
[go] result: sum=7 distance=5 scaled=50
```

The Ballerina compiler runs only at build time. The executable contains the
Go code, the Ballerina runtime and the precompiled Ballerina program, so it
needs no `.bal` files and no `bal` installation to run.

## Quick start

Requires Go 1.27+ and Python 3.

```sh
python3 build.py      # -> bin/calc (bin/calc.exe on Windows)
./bin/calc
```

To cross-compile, set `GOOS` and `GOARCH`. The compiled Ballerina program
(BIR) is platform independent.

```sh
GOOS=linux GOARCH=amd64 python3 build.py
```

## Repository layout

```
bal/                         Ballerina package (org "example", name "calc")
  Ballerina.toml
  calc.bal                   calculate(a, b): langlib + stdlib + Go callback
go/                          Go module
  main.go                    the application: calls calc.Calculate and prints
  calc/calc.go               Go API over the Ballerina program; implements scale
  calc/program.bir           generated: compiled Ballerina program (gitignored)
  cmd/balc/main.go           build-time compiler: bal/ to program.bir
  internal/birpayload/       packs and unpacks compiled packages
build.py                     build script: balc, then go build
.github/workflows/build.yml  CI: build and run on Linux, macOS and Windows
```

## Architecture

The work splits into a **build time** half and a **run time** half. Only the
build half uses the Ballerina compiler (the `projects` API). The executable
only uses the Ballerina runtime (the `runtime` API).

```mermaid
flowchart LR
    subgraph build["Build time (build.py)"]
        src["bal/calc.bal<br/>+ Ballerina.toml"]
        balc["go/cmd/balc<br/>projects API<br/>(full compiler)"]
        bir["go/calc/program.bir<br/>16 BIR packages"]
        gobuild["go build"]
        src --> balc -->|"birpayload.Encode"| bir --> gobuild
    end

    subgraph exe["Run time (bin/calc)"]
        main["main.go"]
        calc["calc package<br/>go:embed program.bir"]
        rt["Ballerina runtime<br/>(BIR interpreter)"]
        libs["lib/rt<br/>native langlib and stdlib code"]
        main -->|"calc.Calculate"| calc
        calc -->|"birpayload.Decode<br/>Init, InvokeFunction"| rt
        rt --> libs
        rt -->|"external scale"| calc
    end

    gobuild --> exe
```

### Components

| Component | Uses | Role |
|---|---|---|
| `bal/calc.bal` | `ballerina/io`, `ballerina/lang.float`, `ballerina/math.vector` | The business logic. Declares `scale` as `external`, so Go provides its body. |
| `go/cmd/balc` | `projects`, `context`, `semtypes` | Loads and compiles the Ballerina package, then writes every resulting BIR package to `program.bir`. Runs only during the build. |
| `go/internal/birpayload` | `bir/codec` | Serializes the compiled packages into one file and back. |
| `go/calc` | `runtime`, `values`, `platform/palnative`, `lib/rt` | Embeds `program.bir`, starts the runtime once, registers `scale`, and exposes the typed `Calculate` function. |
| `go/main.go` | `calc` | The application. It knows nothing about Ballerina. |

## Build flow

```mermaid
sequenceDiagram
    participant B as build.py
    participant C as balc
    participant P as projects API
    participant G as go build

    B->>C: go run ./cmd/balc -o calc/program.bir ../bal
    C->>P: projects.Load(bal/)
    P->>P: parse, resolve symbols and types,<br/>analyze, desugar, generate BIR<br/>(calc plus its 15 dependencies)
    P-->>C: BIRPackages(), in dependency order
    C->>C: birpayload.Encode (bir/codec)
    C-->>B: writes go/calc/program.bir
    B->>G: go build -trimpath -o bin/calc .
    G-->>B: one executable with program.bir embedded
```

1. **Load.** `projects.Load` reads `Ballerina.toml` and resolves
   `ballerina/io`, `ballerina/math.vector` and the langlibs from the stdlib
   sources bundled in the `lib` module.
2. **Compile.** `Package.Compilation()` runs the whole compiler pipeline. Any
   error diagnostic stops the build.
3. **Generate BIR.** `NewBallerinaBackend(compilation).BIRPackages()` returns
   the BIR for `example/calc` and every package it depends on, in dependency
   order (16 packages, about 135 KB).
4. **Serialize.** `birpayload.Encode` writes the packages with `bir/codec`
   in the format `[uint32 count] ([uint32 length] [BIR bytes])*`, big endian.
5. **Embed.** `//go:embed program.bir` in `go/calc` makes `go build` put the
   payload inside the binary. `balc` always runs on the host, and only
   `go build` sees `GOOS`/`GOARCH`, so cross-compiling needs no extra step.

## Run-time flow

```mermaid
sequenceDiagram
    participant M as main.go
    participant C as calc (Go)
    participant R as Ballerina runtime
    participant B as calc.bal

    M->>C: calc.Calculate(3, 4)
    Note over C,R: first call only (sync.OnceValues)
    C->>C: birpayload.Decode(program)
    C->>R: runtime.NewRuntime(pal, typeEnv)
    C->>R: RegisterExternFunction("example", "calc", "scale", scale)
    C->>R: rt.Init(pkg) for each package, then rt.Listen()
    C->>R: LookupFunction("example", "calc", "calculate")
    C->>R: InvokeFunction(fn, [3, 4])
    R->>B: calculate(3, 4)
    B->>B: io:println, vector:euclideanDistance,<br/>float:round
    B->>R: scale(5.0)
    R->>C: scale(ctx, [5.0])  (Go)
    C-->>R: 50.0
    R-->>B: 50.0
    B-->>R: {sum: 7, distance: 5.0, scaled: 50.0}
    R-->>C: *values.Map
    C-->>M: Result{Sum: 7, Distance: 5, Scaled: 50}
```

1. **Start (once).** The first `Calculate` call decodes the embedded payload,
   creates a runtime with the native platform (`palnative`), registers the Go
   implementation of `scale`, and initializes every package in dependency
   order. `rt.Listen()` finishes start-up. With no listeners in the program,
   the runtime begins shutting down at once, but its functions can still be
   called.
2. **Go → Ballerina.** `runtime.LookupFunction` finds `calculate` by
   `org/module:name`, and `runtime.InvokeFunction` runs it synchronously with
   Go values as arguments.
3. **Ballerina → Go.** `calc.bal` declares
   `function scale(float x) returns float = external;`. When Ballerina calls
   it, the runtime looks up the function registered under
   `example/calc:scale` and calls the Go function with the arguments.
4. **Back to Go.** The Ballerina record comes back as `*values.Map`, which
   `Calculate` converts into the Go `Result` struct.

## Design decisions

- **Precompile instead of compiling at startup.** The executable could embed
  the `.bal` sources and compile them on launch, but that would link the whole
  compiler and pay its cost on every start. Precompiled BIR keeps start-up
  fast, and the source never ships.
- **One payload file for all packages.** The runtime needs the BIR of every
  dependency (langlibs and stdlibs too), and it needs them in dependency
  order. A single length-prefixed file keeps that order and embeds with one
  directive. It uses the same format `bal build` embeds.
- **The `calc` package hides Ballerina.** `main.go` sees only
  `calc.Calculate(a, b int64) (Result, error)`. Runtime start-up, function
  lookup and value conversion stay in one place.
- **Lazy, one-time start-up.** `sync.OnceValues` starts the runtime on first
  use and makes concurrent first calls safe.
- **Externs before `Init`.** `RegisterExternFunction` is called before
  `rt.Init`, the same order the runtime's own tests and test harness use.
- **Native code through a blank import.** `_ ".../lib/rt"` registers the Go
  implementations behind the langlibs and stdlibs, such as `io:println` and
  `float:round`. Without it, those calls fail at run time.

## Values across the boundary

| Ballerina | Go |
|---|---|
| `int` | `int64` |
| `float` | `float64` |
| `string` | `string` |
| `boolean` | `bool` |
| record / map | `*values.Map`: `Get(field)`, `Keys()` |
| `()` | `nil` |

A Ballerina panic comes back as the `error` from `InvokeFunction`. A
Ballerina `error` *value* that the function returns comes back as a value.

## Extending

**New Go → Ballerina function:** add a `public function` to `bal/calc.bal`,
then a Go wrapper in `go/calc/calc.go` that calls
`runtime.LookupFunction(rt, "example", "calc", "<name>")` and
`runtime.InvokeFunction`.

**New Ballerina → Go function:** declare it in Ballerina with `= external;`,
write a Go function with the signature
`func(*extern.Context, []values.BalValue) (values.BalValue, error)`, and
register it in `start` with `runtime.RegisterExternFunction` before `Init`.

Rebuild with `python3 build.py`.

## Limitations

- The code assumes the embedded program matches `calc.go`. If a function or
  record field is renamed on one side only, `Calculate` panics instead of
  returning an error.
- `GracefulStop` never runs. This is safe while the Ballerina code starts no
  listeners (for example HTTP services).
- `LookupFunction` and `InvokeFunction` are the APIs the Ballerina test
  runner uses. They aren't a documented, stable embedding API yet.

## Dependencies

The public [ballerina-nutcracker](https://github.com/ballerina-nutcracker/ballerina)
Go modules at `v0.7.0`: `projects` (build time only), `runtime`, `values`,
`bir`, `context`, `semtypes`, `platform` and `lib`.
