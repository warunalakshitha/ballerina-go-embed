# ballerina-go-embed

Call Ballerina code from Go, call Go back from Ballerina, and ship both as
**one executable**.

## Run it

You need Go 1.27+, Python 3 and Ballerina Nutcracker 0.7.0.

1. **Install Ballerina Nutcracker 0.7.0.** Download the zip for your platform
   from the [v0.7.0 release](https://github.com/ballerina-nutcracker/ballerina/releases/tag/v0.7.0)
   and unzip it. It contains `ballerina-0.7.0/bal` (`bal.exe` on Windows).
2. **Build:**
   ```sh
   BAL=~/ballerina-0.7.0/bal python3 build.py
   ```
   You can leave out `BAL` if the Nutcracker `bal` is first on your `PATH`. To
   cross-compile, also set `GOOS` and `GOARCH`.
3. **Run:**
   ```
   $ ./bin/calc
   [go] calling Ballerina
   [bal] calculate(3, 4)
   [go] scale(5) called from Ballerina
   [go] result: sum=7 distance=5 scaled=50
   ```
   `bin/calc` (`bin\calc.exe` on Windows) runs anywhere on its own. It needs
   no `.bal` files and no `bal`.

## Layout

```
bal/calc.bal            calculate(a, b), using io, lang.float, math.vector and a Go callback
go/main.go              the app: calls calc.Calculate and prints the result
go/calc/calc.go         embeds program.bir, starts the runtime, implements scale
go/cmd/birextract/      copies the BIR out of the bal build output
go/internal/birpayload/ decodes the BIR
build.py                bal build, then birextract, then go build
```

## How it works

`build.py` does steps 1–3. Steps 4–9 happen inside `bin/calc`.

1. **`bal build` compiles `bal/`** to BIR, Ballerina's compiled form, for
   `example/calc` and every package it uses.
   *Why:* compiling at build time keeps the compiler and the `.bal` sources
   out of the app.
2. **`birextract` writes that BIR to `go/calc/program.bir`.**
   *Why:* `bal build` 0.7.0 only outputs an executable, with the BIR stored
   in one of its sections.
3. **`go build` embeds `program.bir`** through `//go:embed`.
   *Why:* the result is a single file. BIR is the same on every platform, so
   cross-compiling only affects this step.
4. **Load (first call only).** `calc.Calculate` decodes the embedded BIR
   (`birpayload.Decode`) and creates the runtime (`runtime.NewRuntime`). This
   loads the program; nothing is compiled. `sync.OnceValues` makes steps 4–6
   run once, however many times `Calculate` is called.
5. **Register Go functions.** `runtime.RegisterExternFunction(rt, "example",
   "calc", "scale", scale)` supplies the body of the Ballerina
   `function scale(float x) returns float = external;`.
   The blank import of `lib/rt` does the same for the langlibs and stdlibs.
   *Why:* without it, the first library call, `io:println`, panics.
6. **Initialise.** `rt.Init(pkg)` for each package in dependency order, then
   `rt.Listen()`.
   *Why:* `Init` runs each module's initialisation. `Listen` starts the
   program's listeners; there are none here, but it completes the runtime's
   start-up.
7. **Go → Ballerina.** `runtime.LookupFunction(rt, "example", "calc",
   "calculate")` finds the function, and `runtime.InvokeFunction` runs it
   with `[]values.BalValue{int64(3), int64(4)}`.
8. **Ballerina → Go.** `calculate` calls `scale(5.0)`, which runs the Go
   function from step 5 and returns `50.0` to Ballerina.
9. **Back to Go.** `calculate` returns a record, which arrives as
   `*values.Map`. `Calculate` copies its fields into the Go `Result` struct.
   *Why:* `main.go` works with plain Go types and never touches the runtime.

### How a Ballerina → Go call is linked

Ballerina declares the function without a body:

```ballerina
// bal/calc.bal
function scale(float x) returns float = external;
```

Go supplies the body and registers it under the function's
`org/module:name`, here `example/calc:scale`:

```go
// go/calc/calc.go
func scale(_ *extern.Context, args []values.BalValue) (values.BalValue, error) {
	x := args[0].(float64)
	return x * 10, nil
}

runtime.RegisterExternFunction(rt, "example", "calc", "scale", scale)
```

The compiled call `scale(distance)` carries the same key. The first time it
runs, the runtime looks the key up, finds the Go function and caches it on the
call. So:

- The org and module must match `bal/Ballerina.toml`, and the name must match
  the Ballerina function.
- Arguments arrive in declaration order as Ballerina values (table below). The
  Go return value goes back to Ballerina.
- If nothing is registered, the call panics with `function not found: scale`.
  If the Go function returns an `error`, it becomes a Ballerina panic.
  `Calculate` recovers Ballerina panics and returns them as a Go `error`
  (`ballerina panic: <message>`).

| Ballerina | Go |
|---|---|
| `int` / `float` / `string` / `boolean` | `int64` / `float64` / `string` / `bool` |
| record / map | `*values.Map` (`Get(field)`) |

## Extending

- **Go → Ballerina:** add a `public function` to `bal/calc.bal`, and a wrapper
  in `go/calc/calc.go` that calls `LookupFunction` and `InvokeFunction`.
- **Ballerina → Go:** declare the function `= external;` in Ballerina, and
  register its Go body with `RegisterExternFunction` in `start`.

Then run `build.py` again.

CI (`.github/workflows/build.yml`) builds and runs the app on Linux, macOS and
Windows with the public
[ballerina-nutcracker](https://github.com/ballerina-nutcracker/ballerina)
0.7.0 release and Go modules.
