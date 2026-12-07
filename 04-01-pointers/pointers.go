package main

import "fmt"

func main() {
	age := 32

	var agePointer *int

	agePointer = &age

	fmt.Println("Age: ", age)

	getAdultYear(agePointer)
	fmt.Println("Adult Year : ", age)
}

func getAdultYear(age *int) {
	// return *age - 18
	*age = *age - 18
}
