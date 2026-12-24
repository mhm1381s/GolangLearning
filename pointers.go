package main

import "fmt"

func main(){
	age := 32 // regular variable

	fmt.Println("Age:", age)

	adultYeras := getAdultYeras(age)
	fmt.Println(adultYeras)
}

func getAdultYeras(age int) int {

	return age - 18
}