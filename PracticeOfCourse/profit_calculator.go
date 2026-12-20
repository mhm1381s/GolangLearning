
package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
)

const resultFile = "Profit_calculator.txt"

func main() {
	revenue, err := getUserInput("Revenue: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	expenses, err := getUserInput("Expenses: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	taxRate, err := getUserInput("Tax Rate: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	ebt, profit, ratio, err := calculateFinancials(
		revenue, expenses, taxRate,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("EBT: %.1f\n", ebt)
	fmt.Printf("Profit: %.1f\n", profit)
	fmt.Printf("Ratio: %.3f\n", ratio)

	err = writeResultToFile(
		revenue, expenses, taxRate, ebt, profit, ratio,
	)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Results saved successfully.")
}

func getUserInput(infoText string) (float64, error) {
	fmt.Print(infoText)

	var input string

	_, err := fmt.Scan(&input)
	if err != nil {
		return 0, errors.New("failed to read user input")
	}

	value, err := strconv.ParseFloat(input, 64)
	if err != nil {
		return 0, errors.New("please enter a valid number")
	}

	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, errors.New("number must be finite")
	}

	if value <= 0 {
		return 0, errors.New("number must be greater than zero")
	}

	return value, nil
}

func calculateFinancials(
	revenue, expenses, taxRate float64,
) (float64, float64, float64, error) {

	if taxRate >= 100 {
		return 0, 0, 0, errors.New(
			"tax rate must be less than 100 percent",
		)
	}

	ebt := revenue - expenses
	profit := ebt * (1 - taxRate/100)

	if profit == 0 {
		return 0, 0, 0, errors.New(
			"cannot calculate ratio: profit is zero",
		)
	}

	ratio := ebt / profit

	if math.IsNaN(ratio) || math.IsInf(ratio, 0) {
		return 0, 0, 0, errors.New(
			"financial calculation produced an invalid result",
		)
	}

	return ebt, profit, ratio, nil
}

func writeResultToFile(
	revenue, expenses, taxRate, ebt, profit, ratio float64,
) error {

	result := fmt.Sprintf(
		"--- Profit Calculator ---\n"+
			"Revenue: %.1f\n"+
			"Expenses: %.1f\n"+
			"Tax Rate: %.1f%%\n"+
			"EBT: %.1f\n"+
			"Profit: %.1f\n"+
			"Ratio: %.3f\n",
		revenue, expenses, taxRate, ebt, profit, ratio,
	)

	err := os.WriteFile(resultFile, []byte(result), 0644)

	if err != nil {
		return fmt.Errorf("failed to save results: %w", err)
	}

	return nil
}
