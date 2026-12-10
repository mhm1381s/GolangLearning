package main

import (
	"fmt"
	"math"
)

func main() {
	var investmentAmount float64 = 1000
	years, exceptedReturnRate  := 10.0, 5.5

	var futureValue = investmentAmount * math.Pow( 1 + exceptedReturnRate/100, years )
	fmt.Println(futureValue)
}