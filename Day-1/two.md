package main

import "fmt"

func two(){
	//	Task 2
	var name string = "Anshuman"
	age := 21
	var salary float64 = 45000.50
	const country = "India"
	fmt.Printf("Name: %v\n", name )
	fmt.Printf("Age: %v\n", age)
	fmt.Printf("Salary: %.2f\n", salary)
	fmt.Printf("Country: %v\n", country)
	age = 22
	fmt.Printf("Updated Age: %v\n", age)
}