package main

import "fmt"

func four(){
	a := 20
	b := 6
	fmt.Printf("Addition: %v\n", a+b)
	fmt.Printf("Subtraction: %v\n", a-b)
	fmt.Printf("Multiplication: %v\n", a*b)
	fmt.Printf("Division: %v\n", a/b)
	fmt.Printf("Modulus: %v\n", a%b)
	fmt.Printf("Is a greater than b? %v\n", a>b)
	fmt.Printf("Are both greater than 5? %v\n", a>5 && b>5)
	fmt.Printf("Is either equal to 10? %v\n", a==10 || b==10)
	a += 5 
	fmt.Printf("Updated a: %v\n", a)
	b++
	fmt.Printf("Updated b: %v\n", b)

}