// Package calc calls the Ballerina code in ../../bal, which build.py compiles
// to program.bir and go:embed bundles into the binary.
package calc

import (
	_ "embed"
	"sync"

	_ "github.com/ballerina-nutcracker/ballerina/lib/rt" // native langlib/stdlib code
	"github.com/ballerina-nutcracker/ballerina/platform/palnative"
	"github.com/ballerina-nutcracker/ballerina/runtime"
	"github.com/ballerina-nutcracker/ballerina/values"

	"github.com/warunalakshitha/ballerina-go-embed/go/internal/birpayload"
)

//go:generate go run ../cmd/balc -o program.bir ../../bal

//go:embed program.bir
var program []byte

type Result struct {
	Sum      int64
	Distance float64
}

// start initialises the Ballerina runtime once.
var start = sync.OnceValues(func() (*runtime.Runtime, error) {
	pkgs, tyEnv, err := birpayload.Decode(program)
	if err != nil {
		return nil, err
	}
	pal, _ := palnative.NewPlatform()
	rt := runtime.NewRuntime(pal, tyEnv)
	for _, pkg := range pkgs { // dependency order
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
	return Result{Sum: sum.(int64), Distance: distance.(float64)}, nil
}
