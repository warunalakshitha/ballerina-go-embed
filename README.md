# ballerina-go-embed

Call Ballerina code from Go, call Go back from Ballerina, and ship both as
**one executable**.

```
$ python3 build.py && ./bin/calc
[go] calling Ballerina
[bal] calculate(3, 4)
[go] scale(5) called from Ballerina
[go] result: sum=7 distance=5 scaled=50
```

Requires Go 1.27+ and Python 3. To cross-compile, set `GOOS`/`GOARCH`.

## Layout

```
bal/calc.bal            calculate(a, b): langlib + stdlib + Go callback
go/main.go              application: calls calc.Calculate
go/calc/calc.go         embeds the compiled program, runs it, implements scale
go/cmd/balc/            build-time compiler: bal/ to go/calc/program.bir
go/internal/birpayload/ packs compiled packages into one file and back
build.py                runs balc, then go build
```

## How it works

```mermaid
flowchart LR
    subgraph build["Build time (build.py)"]
        src["bal/"] -->|"balc<br/>projects API"| bir["program.bir"] -->|"go:embed"| gobuild["go build"]
    end
    subgraph exe["Run time (bin/calc)"]
        main["main.go"] -->|"Calculate"| calc["calc"]
        calc -->|"InvokeFunction"| rt["Ballerina runtime"]
        rt -->|"external scale"| calc
    end
    gobuild --> exe
```

1. **Build.** `balc` compiles `bal/` with the `projects` API and writes the BIR
   of `example/calc` and all its dependencies to `go/calc/program.bir`.
   `go build` embeds that file, so the compiler isn't in the executable.
2. **Start.** On the first call, `calc` decodes the BIR and creates the
   runtime with `runtime.NewRuntime`. It registers `scale` with
   `runtime.RegisterExternFunction`, then calls `rt.Init` for each package
   and `rt.Listen()`.
3. **Go → Ballerina.** `runtime.LookupFunction(rt, "example", "calc",
   "calculate")`, then `runtime.InvokeFunction`.
4. **Ballerina → Go.** `function scale(float x) returns float = external;`
   runs the Go function registered under `example/calc:scale`.
5. **Back to Go.** The returned record arrives as `*values.Map`, and
   `Calculate` converts it to `Result`.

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
