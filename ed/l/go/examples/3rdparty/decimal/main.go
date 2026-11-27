package main

import (
	"fmt"
	"github.com/shopspring/decimal"
)

func main() {
	f1()
}

func f1() {
	v, err := decimal.NewFromString("123456789012345678901234567890123456789.0123456789012345678901234567890123456789")
	if err != nil {
		panic(err)
	}
	fmt.Println("val:", v.String()) // val: 123456789012345678901234567890123456789.0123456789012345678901234567890123456789
}
