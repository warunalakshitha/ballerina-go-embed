// Package calc calls the Ballerina code in ../../bal, which build.py compiles
// to program.bir and go:embed bundles into the binary.
package calc

import (
	_ "embed"
	"fmt"
	"sync"

	_ "github.com/ballerina-nutcracker/ballerina/lib/rt" // native langlib/stdlib code
	"github.com/ballerina-nutcracker/ballerina/platform/palnative"
	"github.com/ballerina-nutcracker/ballerina/runtime"
	"github.com/ballerina-nutcracker/ballerina/runtime/extern"
	"github.com/ballerina-nutcracker/ballerina/values"

	"github.com/warunalakshitha/ballerina-go-embed/go/internal/birpayload"
)

//go:generate go run ../cmd/balc -o program.bir ../../bal

//go:embed program.bir
var program []byte

type Result struct {
	Sum      int64
	Distance float64
	Scaled   float64
}

// scale implements the Ballerina `external` function scale.
func scale(_ *extern.Context, args []values.BalValue) (values.BalValue, error) {
	x := args[0].(float64)
	fmt.Printf("[go] scale(%g) called from Ballerina\n", x)
	return x * 10, nil
}

// start initialises the Ballerina runtime once.
var start = sync.OnceValues(func() (*runtime.Runtime, error) {
	pkgs, tyEnv, err := birpayload.Decode(program)
	if err != nil {
		return nil, err
	}
	pal, _ := palnative.NewPlatform()
	rt := runtime.NewRuntime(pal, tyEnv)
	// Externs must be registered before Init.
	runtime.RegisterExternFunction(rt, "example", "calc", "scale", scale)
	// Packages are in dependency order.
	for _, pkg := range pkgs {
		if err := rt.Init(*pkg); err != nil {
			return nil, err
		}
	}
	rt.Listen()
	return rt, nil
})

func Calculate(a, b int64) (Result, error) {
	rt, err := start()
	if err != nil {
		return Result{}, err
	}
	fn, _ := runtime.LookupFunction(rt, "example", "calc", "calculate")
	v, err := runtime.InvokeFunction(rt, fn, []values.BalValue{a, b})
	if err != nil {
		return Result{}, err
	}
	rec := v.(*values.Map)
	sum, _ := rec.Get("sum")
	distance, _ := rec.Get("distance")
	scaled, _ := rec.Get("scaled")
	return Result{Sum: sum.(int64), Distance: distance.(float64), Scaled: scaled.(float64)}, nil
}
