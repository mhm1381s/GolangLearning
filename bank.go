package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const accountBalanceFile = "balance.txt"

func getBalanceFromFile() (float64, error){
	data, err := os.ReadFile(accountBalanceFile)
	
	if err != nil{
		return 1000, errors.New("faild to find balance file.")
	} 

	balanceText := string(data)
	balance, err := strconv.ParseFloat(balanceText, 64)

	if err != nil {
		return 1000, errors.New("Failed to parse stored balance value.")
	}

	return balance, nil
}

func writeBalanceToFile(balance float64) {
	balanceText	:= fmt.Sprint(balance)
	os.WriteFile("balance.txt", []byte(balanceText), 0644)
}

func main() {
	var accountBalance, err = getBalanceFromFile()

	if err != nil{
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("----------")
		// تابع پنیک رو اضافه کردیم برای مواقعی که اصلا نمیخوایم ارور رو رفع کنیم و فایل اصلا وجود نداره مربوط به درس زمان وحشت فصل یک
		panic("sorry i can't continue because not found a 'balance.txt' file")
	}

	fmt.Println("Welcome go to the bank!")

	for {
		
	fmt.Println("Welcome to Go Bank!")
	fmt.Println("What do you want to do?")
	fmt.Println("1. Check balance")
	fmt.Println("2. Deposit money")
	fmt.Println("3. Withdraw money")
	fmt.Println("4. Exit")

	var choice int
	fmt.Print("your choice? : ")
	fmt.Scan(&choice)

	switch choice {
	case 1 : 
	fmt.Println("your Balance is", accountBalance)
	case 2 :
		fmt.Print("your deposit:")
		var depositAmount float64
		fmt.Scan(&depositAmount)

		if depositAmount <= 0 {
			fmt.Println("Invalid amount . Must be greater than 0. ")
			// return
			continue
		}

		accountBalance += depositAmount
		fmt.Println("balance updated! New Amount :", accountBalance)
		writeBalanceToFile(accountBalance)
	
	case 3 : 
	fmt.Print("Withdrawal amount: ")
		var withdrawalAmount float64
		fmt. Scan(&withdrawalAmount)

		if withdrawalAmount <= 0 {
			fmt.Println("Invalid amount . Must be greater than 0. ")
		}

		if withdrawalAmount > accountBalance {
			fmt.Println("Invalid amount .You can't withdraw more than you have.")
			return 
		}

		accountBalance -= withdrawalAmount // accountBalance = accountBalance - withdrawalAmount
		fmt.Println("Balance updated! New amount:", accountBalance)
		fmt.Println("Thanks for choosing our bank")

		writeBalanceToFile(accountBalance)

		default : 
		fmt.Println("Goodbye")
		fmt.Println("Thanks for choosing our bank")
		return
		// break
		}
	}
}