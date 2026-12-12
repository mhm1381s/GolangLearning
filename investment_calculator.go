package main

import "fmt"

func main() {
	revenue := getUserData("Please enter the Revenue: ")
	expenses := getUserData("Please enter the Expenses: ")
	taxRate := getUserData("Please enter the Tax Rate: ")

	ebt, profit, ratio := calculateProfit(revenue, expenses, taxRate)

	fmt.Printf("Your EBT is: %.2f\n", ebt)
	fmt.Printf("Your Profit is: %.2f\n", profit)
	fmt.Printf("Your Ratio is: %.2f\n", ratio)
}

func getUserData(text string) float64 {
	var data float64
	fmt.Print(text)
	fmt.Scan(&data)
	return data
}

func calculateProfit(revenue, expenses, taxRate float64) (float64, float64, float64) {
	ebt := revenue - expenses
	profit := ebt * (1 - taxRate/100)
	ratio := ebt / profit

	return ebt, profit, ratio
}