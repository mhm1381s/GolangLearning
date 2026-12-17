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
		fmt.Print("Withdrawal amount: ")
		var withdrawalAmount float64
		fmt. Scan(&withdrawalAmount)
		AccountBalance -= withdrawalAmount // accountBalance = accountBalance - withdrawalAmount
		fmt. Println("Balance updated! New amount:", AccountBalance)
	} else {
		fmt.Println("Your choice:", choice)
	}
}