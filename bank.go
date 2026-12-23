package main

import (
	"fmt"
	"github.com/mhm1381s/GolangLearning/fileops"
	"math"
)

const accountBalanceFile = "balance.txt"

func main() {
	accountBalance, err := fileops.GetFloatFromFile(accountBalanceFile)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	fmt.Println("Welcome go to the bank!")
	for {
		presentOptions()
		var choice int
		fmt.Print("your choice? : ")
		if _, err := fmt.Scan(&choice); err != nil {
			fmt.Println("Invalid choice:", err)
			return
		}
		switch choice {
		case 1:
			fmt.Println("your Balance is", accountBalance)
		case 2, 3:
			var amount float64
			if choice == 2 {
				fmt.Print("your deposit:")
			} else {
				fmt.Print("Withdrawal amount: ")
			}
			if _, err := fmt.Scan(&amount); err != nil {
				fmt.Println("Invalid amount:", err)
				return
			}
			if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
				fmt.Println("Invalid amount. Must be greater than 0.")
				continue
			}
			if choice == 3 && amount > accountBalance {
				fmt.Println("Invalid amount. You can't withdraw more than you have.")
				continue
			}
			nextBalance := accountBalance + amount
			if choice == 3 {
				nextBalance = accountBalance - amount
			}
			if err := fileops.WriteFloatToFile(nextBalance, accountBalanceFile); err != nil {
				fmt.Println("Could not save balance:", err)
				continue
			}
			accountBalance = nextBalance
			fmt.Println("Balance updated! New amount:", accountBalance)
		case 4:
			fmt.Println("Goodbye")
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
