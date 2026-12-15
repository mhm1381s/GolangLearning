package main

import "fmt"

func main() {
	var AccountBalance = 1000.0

	fmt.Println("Welcome to Go Bank!")
	fmt.Println("What do you want to do?")
	fmt.Println("1. Check balance")
	fmt.Println("2. Deposit money")
	fmt.Println("3. Withdraw money")
	fmt.Println("4. Exit")

	var choice int
	fmt.Print("your choice? : ")
	fmt.Scan(&choice)

	if choice == 1 {
		fmt.Println("your Balance is", AccountBalance)
	} else if choice == 2 {
		fmt.Print("your deposit:")
		var depositAmount float64
		fmt.Scan(&depositAmount)
		AccountBalance += depositAmount
		fmt.Println("balance updated! New Amount :", AccountBalance)
	} else if choice == 3 {
		fmt.Print("your withdraw:")
		var withdrawAmount float64
		fmt.Scan(&withdrawAmount)
		if withdrawAmount > 0 && withdrawAmount <= AccountBalance {
			AccountBalance -= withdrawAmount
			fmt.Println("withdrawal successful! New Balance:", AccountBalance)
		} else {
			fmt.Println("invalid amount! must be positive and <= balance")
		}
	} else if choice == 4 {
		fmt.Println("Thank you for using Go Bank. Goodbye!")
	} else {
		fmt.Println("invalid choice! please select 1-4")
	}
}