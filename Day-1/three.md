package main

import "fmt"

func three(){
	//	Task 3
	var num1 int = 25
	var num2 float64 = 10.5
	result := float64(num1) + num2
	fmt.Printf("Converted Addition: %.2f\n", result)
	newNum2 := int(num2)
	fmt.Printf("Converted Integer: %v\n", newNum2)
}