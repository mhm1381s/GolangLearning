package main

import (
	"fmt"
	 "github.com/mhm1381s/GolangLearning/fileops"
)

const accountBalanceFile = "balance.txt"



func main() {
	var accountBalance, err = fileops.GetFloatFromFile(accountBalanceFile)

	if err != nil{
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("----------")
		// تابع پنیک رو اضافه کردیم برای مواقعی که اصلا نمیخوایم ارور رو رفع کنیم و فایل اصلا وجود نداره مربوط به درس زمان وحشت فصل یک
		panic("sorry i can't continue because not found a 'balance.txt' file")
	}

	fmt.Println("Welcome go to the bank!")

	for {
		
	presentOptions()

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
		fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
	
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

		fileops.WriteFloatToFile(accountBalance, accountBalanceFile)

		default : 
		fmt.Println("Goodbye")
		fmt.Println("Thanks for choosing our bank")
		return
		// break
		}
	}
}