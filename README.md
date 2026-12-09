# ballerina-go-embed

Call Ballerina code from Go, call Go back from Ballerina, and ship both as
**one executable**.

## Run it

You need Go 1.27+, Python 3 and Ballerina Nutcracker 0.7.0.

1. **Install Ballerina Nutcracker 0.7.0.** Download the zip for your platform
   from the [v0.7.0 release](https://github.com/ballerina-nutcracker/ballerina/releases/tag/v0.7.0)
   and unzip it. You get `ballerina-0.7.0/bal`.
2. **Build:**
   ```sh
   BAL=~/ballerina-0.7.0/bal python3 build.py
   ```
   `BAL` can be left out if the Nutcracker `bal` is first on your `PATH`. To
   cross-compile, also set `GOOS` and `GOARCH`.
3. **Run:**
   ```
   $ ./bin/calc
   [go] calling Ballerina
   [bal] calculate(3, 4)
   [go] scale(5) called from Ballerina
   [go] result: sum=7 distance=5 scaled=50
   ```
   `bin/calc` is self-contained. Copy it anywhere: it needs no `.bal` files and
   no `bal`.

## Layout

```
bal/calc.bal            calculate(a, b): langlib + stdlib + Go callback
go/main.go              application: calls calc.Calculate
go/calc/calc.go         embeds the compiled program, runs it, implements scale
go/cmd/birextract/      copies the BIR out of the bal build output
go/internal/birpayload/ decodes the BIR packages
build.py                bal build, birextract, go build
```

## What happens, step by step

```mermaid
flowchart LR
    subgraph build["Build time (build.py)"]
        src["bal/"] -->|"bal build<br/>+ birextract"| bir["program.bir"] -->|"go:embed"| gobuild["go build"]
    end
    subgraph exe["Run time (bin/calc)"]
        main["main.go"] -->|"Calculate"| calc["calc"]
        calc -->|"InvokeFunction"| rt["Ballerina runtime"]
        rt -->|"external scale"| calc
    end
    gobuild --> exe
```

### Build time (`build.py`)

1. **`bal build` compiles `bal/`.** It produces BIR (Ballerina's compiled
   form) for `example/calc` and every package it uses, and stores it inside
   its output executable.
   *Why:* compiling once at build time means the app never ships the compiler
   or the `.bal` sources, and starts fast.
2. **`birextract` copies the BIR out** to `go/calc/program.bir`.
   *Why:* `bal build` 0.7.0 can only write an executable, so the BIR has to be
   read back out of its binary section.
3. **`go build` embeds `program.bir`** through `//go:embed` in `go/calc`.
   *Why:* the result is one file to ship. BIR is platform independent, so
   cross-compiling only changes this step.

### Run time (`bin/calc`)

4. **Decode the BIR.** The first `calc.Calculate` call turns the embedded
   bytes back into BIR packages (`birpayload.Decode`).
   *Why:* this is loading, not compiling. `sync.OnceValues` makes it happen
   only once.
5. **Create the runtime.** `runtime.NewRuntime` with the native platform
   (`palnative`). The blank import of `lib/rt` registers the Go code behind
   the langlibs and stdlibs, such as `io:println` and `float:round`.
   *Why:* without that import, those library calls fail at run time.
6. **Register the Go callback.** `runtime.RegisterExternFunction(rt,
   "example", "calc", "scale", scale)`.
   *Why:* Ballerina declares `scale` as `external`, so Go has to supply its
   body, and the registration has to come before `Init`.
7. **Initialise the packages.** `rt.Init(pkg)` for each package in dependency
   order, then `rt.Listen()`.
   *Why:* this runs each module's initialisation, such as module-level
   variables, before any function is called.
8. **Go → Ballerina.** `runtime.LookupFunction(rt, "example", "calc",
   "calculate")`, then `runtime.InvokeFunction(rt, fn, args)`.
   *Why:* functions are found by `org/module:name`, and the runtime's
   interpreter executes their BIR.
9. **Ballerina → Go.** `calculate` calls `scale(distance)`, which runs the Go
   function from step 6 and returns its result to Ballerina.
10. **Back to Go.** `calculate` returns a record, which arrives as
    `*values.Map`. `Calculate` converts it to the Go `Result` struct.
    *Why:* `main.go` then works with plain Go types and never touches the
    runtime.

| Ballerina | Go |
|---|---|
| `int` / `float` / `string` / `boolean` | `int64` / `float64` / `string` / `bool` |
| record / map | `*values.Map` (`Get(field)`) |

## Extending

- **Go → Ballerina:** add a `public function` to `bal/calc.bal` and a wrapper
  in `go/calc/calc.go` that calls `LookupFunction` and `InvokeFunction`.
- **Ballerina → Go:** declare the function `= external;` in Ballerina and
  register a Go function with `RegisterExternFunction` before `Init`.

Then run `python3 build.py` again.

Built on the public
[ballerina-nutcracker](https://github.com/ballerina-nutcracker/ballerina) Go
modules (`v0.7.0`).
