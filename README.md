# ballerina-go-embed

Call Ballerina code from Go and ship both as **one executable**.

- `bal/`: a Ballerina package. `calculate(a, b)` uses a langlib
  (`lang.float`) and stdlibs (`ballerina/io`, `ballerina/math.vector`) and
  returns a record.
- `go/`: a Go module.
  - `cmd/balc`: a build-time tool that compiles `bal/` to BIR with the
    Ballerina `projects` API.
  - `calc`: embeds the BIR (`go:embed`) and calls it with the Ballerina
    `runtime` API.
  - `main.go`: calls `calc.Calculate` and prints the result.

The Ballerina compiler runs only at build time. The executable needs no `.bal`
files or `bal` installation.

## Build and run

Requires Go 1.27+ and Python 3.

```sh
python3 build.py
./bin/calc
```

```
[go] calling Ballerina
[bal] calculate(3, 4)
[go] result: sum=7 distance=5
```

To cross-compile, set `GOOS` and `GOARCH`, for example
`GOOS=linux GOARCH=amd64 python3 build.py`.

## How it works

1. **Compile** (`go/cmd/balc`): `projects.Load`, then
   `Package.Compilation()`, then `NewBallerinaBackend(...).BIRPackages()`,
   serialized with `bir/codec` into `go/calc/program.bir`.
2. **Embed** (`go/calc`): `//go:embed program.bir`.
3. **Run**: decode the BIR, then `runtime.NewRuntime`, then `rt.Init(pkg)`
   for each package, then `rt.Listen()`.
4. **Call**: `runtime.LookupFunction(rt, "example", "calc", "calculate")`,
   then `runtime.InvokeFunction(rt, fn, args)`.

| Ballerina    | Go                                     |
|--------------|----------------------------------------|
| `int`        | `int64`                                |
| `float`      | `float64`                              |
| `string`     | `string`                               |
| record / map | `*values.Map` (`Get(field)`)           |

Dependencies are the public
[ballerina-nutcracker](https://github.com/ballerina-nutcracker/ballerina) Go
modules (`v0.7.0`).
