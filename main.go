package main

import (
	"fmt"
	"math"
)

func main() {
	const IMTPower float64 = 2
	userHeight := 1.71
	userWeight := 112.0
	IMT := userWeight / math.Pow(userHeight, IMTPower)
	fmt.Print(IMT)
}
