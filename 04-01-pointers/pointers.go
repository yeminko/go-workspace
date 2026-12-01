package main

import "fmt"

func main() {
	age := 32

	agePointer := &age

	fmt.Println("Age: ", age)

	adultYears := getAdultYear(age)
	fmt.Println("Adult Year: ", adultYears)
}

func getAdultYear(age int) int {
	return age - 18
}
