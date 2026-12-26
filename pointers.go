package main

import "fmt"

func main(){
	age := 32 // regular variable

	var agePointer *int
	agePointer = &age

	fmt.Println("Age:", *agePointer)

	// adultYeras := getAdultYeras(age)
	// fmt.Println(adultYeras)
}

func getAdultYeras (age int) int {

	return age - 18
}