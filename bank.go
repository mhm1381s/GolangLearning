package main

import (
	"fmt"
	"strconv"
)

func main() {

	var AccountBalance = 1000.0

	fmt.Println("Welcome to Go Bank!")

	for {
		fmt.Println("What do you want to do?")
		fmt.Println("1. Check balance")
		fmt.Println("2. Deposit money")
		fmt.Println("3. Withdraw money")
		fmt.Println("4. Exit")

		var choice int
		fmt.Print("your choice? : ")
		if _, err := fmt.Scan(&choice); err != nil {
			return
		}

		// wantsCheckBalance := choice == 1

		if choice == 1 {
			fmt.Println("your Balance is\t", AccountBalance)
		} else if choice == 2 {
			fmt.Print("your deposit:")
			var depositAmount float64
			fmt.Scan(&depositAmount)
			AccountBalance += depositAmount // accountBalance = accountBalance + depositAmount
			fmt.Println("balance updated! New Amount : ", AccountBalance)
		} else if choice == 3 {
			fmt.Print("your withdrawal:")
			var amount string
			if _, err := fmt.Scan(&amount); err != nil {
				return
			}

			withdrawAmount, err := strconv.ParseFloat(amount, 64)
			if err != nil || !(withdrawAmount > 0) {
				fmt.Println("withdrawal amount must be a positive number!")
			} else if withdrawAmount > AccountBalance {
				fmt.Println("not enough balance!")
			} else {
				AccountBalance -= withdrawAmount
				fmt.Println("balance updated! New Amount : ", AccountBalance)
			}
		} else if choice == 4 {
			fmt.Println("Thanks for using Go Bank! Goodbye!")
			return
		} else {
			fmt.Println("invalid choice!")
		}
	}
}
