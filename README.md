# ballerina-go-embed

Call Ballerina code from a Go application and ship both as **one executable**.

```
go main ──► calc.Engine.Calculate ──► Ballerina calculate() ──► goScale() in Go
   ▲                                         │
   └─────────────── Result record ◄──────────┘
```

- `bal/`: a Ballerina package with arithmetic that uses langlibs (`lang.int`,
  `lang.float`) and stdlibs (`ballerina/io`, `ballerina/math.vector`), and calls
  back into Go through an `external` function.
- `go/`: a Go module.
  - `cmd/balc`: a build-time tool that compiles `bal/` to BIR with the
    Ballerina `projects` API.
  - `calc`: a Go package that embeds the BIR (`go:embed`), runs it with the
    Ballerina `runtime` API and exposes a typed Go API.
  - `main.go`: the application.

The Ballerina compiler runs only at build time. The executable carries the
precompiled BIR plus the runtime, and needs no `.bal` files or `bal`
installation.

## Requirements

- Go 1.27+
- Python 3

Dependencies are the public
[ballerina-nutcracker](https://github.com/ballerina-nutcracker/ballerina) Go
modules (`v0.7.0`).

## Build and run

```sh
python3 build.py
./bin/calc        # uses 3 and 4
./bin/calc 6 8
```

Cross-compile (BIR is platform independent):

```sh
python3 build.py --goos linux --goarch amd64
```

If you build manually, generate `go/calc/program.bir` first:

```sh
cd go
go generate ./calc
go build -o ../bin/calc .
```

## How it works

1. **Compile** (`go/cmd/balc`): `projects.Load`, then `Package.Compilation()`,
   then `NewBallerinaBackend(...).BIRPackages()`, serialized with `bir/codec`
   into `go/calc/program.bir`.
2. **Embed** (`go/calc`): `//go:embed program.bir`.
3. **Run** (`go/calc`): decode the BIR, then `runtime.NewRuntime`, then
   `RegisterExternFunction` for Go callbacks, then `rt.Init(pkg)` for each
   package in dependency order, then `rt.Listen()`.
4. **Call**: `runtime.LookupFunction(rt, org, module, name)`, then
   `runtime.InvokeFunction(rt, fn, args)`.

### Value mapping

| Ballerina        | Go                                         |
|------------------|--------------------------------------------|
| `int`            | `int64`                                    |
| `float`          | `float64`                                  |
| `string`         | `string`                                   |
| `boolean`        | `bool`                                     |
| record / map     | `*values.Map` (`Get(field)`, `Keys()`)     |
| `()`             | `nil`                                      |

A Ballerina panic is returned as the Go `error` from `InvokeFunction`. A
returned Ballerina `error` value comes back as a value.

## Adding a function

1. Add a `public function` to `bal/calc.bal`.
2. Add a typed wrapper in `go/calc/calc.go` that uses `e.call("name", args...)`.
3. For Go code callable from Ballerina, declare
   `function f(...) returns T = external;` in Ballerina and register it with
   `runtime.RegisterExternFunction` before `rt.Init`.
