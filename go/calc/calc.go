// Package calc gives Go a typed API over the Ballerina code in ../../bal.
//
// The Ballerina package is compiled ahead of time to program.bir (see
// build.py), embedded into the Go binary, and executed by the Ballerina
// runtime. No compiler or .bal source is needed at run time.
package calc

import (
	_ "embed"
	"fmt"

	_ "github.com/ballerina-nutcracker/ballerina/lib/rt" // native langlib/stdlib implementations
	"github.com/ballerina-nutcracker/ballerina/platform/palnative"
	"github.com/ballerina-nutcracker/ballerina/runtime"
	"github.com/ballerina-nutcracker/ballerina/runtime/extern"
	"github.com/ballerina-nutcracker/ballerina/values"

	"github.com/warunalakshitha/ballerina-go-embed/go/internal/birpayload"
)

//go:generate go run ../cmd/balc -o program.bir ../../bal

//go:embed program.bir
var program []byte

// Result mirrors the Ballerina Result record.
type Result struct {
	Sum      int64
	Product  int64
	Hex      string
	Distance float64
	Norm     float64
	Scaled   float64
}

// ScaleFunc implements the Ballerina `goScale` external function.
type ScaleFunc func(x float64) float64

// Engine is an initialised Ballerina runtime running the embedded program.
type Engine struct {
	rt      *runtime.Runtime
	org     string
	module  string
	cleanup func()
}

// New loads the embedded program. scale is called whenever the Ballerina
// code calls its external goScale function.
func New(scale ScaleFunc) (*Engine, error) {
	pkgs, tyEnv, err := birpayload.Decode(program)
	if err != nil {
		return nil, fmt.Errorf("decoding embedded BIR: %w", err)
	}
	// Packages are in dependency order, so the root package comes last.
	root := pkgs[len(pkgs)-1]
	org, module := root.PackageID.OrgName.Value(), root.PackageID.PkgName.Value()

	pal, cleanup := palnative.NewPlatform()
	rt := runtime.NewRuntime(pal, tyEnv)

	// External functions must be registered before Init.
	runtime.RegisterExternFunction(rt, org, module, "goScale",
		func(_ *extern.Context, args []values.BalValue) (values.BalValue, error) {
			return scale(args[0].(float64)), nil
		})

	for _, pkg := range pkgs {
		if err := rt.Init(*pkg); err != nil {
			cleanup()
			return nil, err
		}
	}
	rt.Listen()
	return &Engine{rt: rt, org: org, module: module, cleanup: cleanup}, nil
}

// Calculate calls the Ballerina calculate function.
func (e *Engine) Calculate(a, b int64) (Result, error) {
	v, err := e.call("calculate", a, b)
	if err != nil {
		return Result{}, err
	}
	rec, ok := v.(*values.Map)
	if !ok {
		return Result{}, fmt.Errorf("calculate returned %T, want record", v)
	}
	return Result{
		Sum:      field[int64](rec, "sum"),
		Product:  field[int64](rec, "product"),
		Hex:      field[string](rec, "hex"),
		Distance: field[float64](rec, "distance"),
		Norm:     field[float64](rec, "norm"),
		Scaled:   field[float64](rec, "scaled"),
	}, nil
}

// Close runs graceful-stop handlers and releases signal handlers.
func (e *Engine) Close() {
	e.rt.GracefulStop()
	e.cleanup()
}

func (e *Engine) call(fn string, args ...values.BalValue) (values.BalValue, error) {
	h, ok := runtime.LookupFunction(e.rt, e.org, e.module, fn)
	if !ok {
		return nil, fmt.Errorf("function %s/%s:%s not found", e.org, e.module, fn)
	}
	// A Ballerina panic comes back as err.
	return runtime.InvokeFunction(e.rt, h, args)
}

func field[T any](rec *values.Map, name string) T {
	v, _ := rec.Get(name)
	t, _ := v.(T)
	return t
}
