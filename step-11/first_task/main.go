package main

import (
	"fmt"
)

type MyType interface {
	int | int8 | int16 | int32 | int64 | float32 | float64
}

func Sum[T MyType](elems []T) T {
	var sum T
	sum = 0
	for _, item := range elems {
		sum += item
	}
	return sum
}

func main() {
	a, b, c := 2.5, 3.4, 7.1
	fmt.Println(Sum([]float64{a, b, c}))
}
