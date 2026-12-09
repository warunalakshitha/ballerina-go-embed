package main

import (
	"fmt"
	"log"

	"github.com/warunalakshitha/ballerina-go-embed/go/calc"
)

func main() {
	fmt.Println("[go] calling Ballerina")
	res, err := calc.Calculate(3, 4)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("[go] result: sum=%d distance=%g scaled=%g\n", res.Sum, res.Distance, res.Scaled)
}
