// Command calc shows a Go -> Ballerina -> Go round trip: Go calls a
// Ballerina function, the Ballerina code calls back into a Go function, and
// Go prints the record Ballerina returns.
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/warunalakshitha/ballerina-go-embed/go/calc"
)

func main() {
	a, b := int64(3), int64(4)
	if len(os.Args) == 3 {
		a, b = mustInt(os.Args[1]), mustInt(os.Args[2])
	}

	engine, err := calc.New(func(x float64) float64 {
		fmt.Printf("    [go] goScale(%g) -> %g\n", x, x*10)
		return x * 10
	})
	if err != nil {
		log.Fatal(err)
	}
	defer engine.Close()

	fmt.Printf("[go] calling Ballerina calculate(%d, %d)\n", a, b)
	res, err := engine.Calculate(a, b)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("[go] result from Ballerina:")
	fmt.Printf("     sum=%d product=%d hex=%s\n", res.Sum, res.Product, res.Hex)
	fmt.Printf("     distance=%g norm=%g scaled=%g\n", res.Distance, res.Norm, res.Scaled)
}

func mustInt(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		log.Fatalf("not an int: %q", s)
	}
	return n
}
