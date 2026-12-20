package main

import "fmt"

func five(){
	employeeName := "Hrishi"
	employeeSalary := 120000

	fmt.Printf("Employee: %v\n", employeeName)
	fmt.Printf("Salary: %v\n", employeeSalary)
	if employeeSalary >= 10000 {
		fmt.Printf("Classification: High Salary")
	} else if employeeSalary >= 50000 {
		fmt.Printf("Classification: Moderate Salary")
	} else if employeeSalary >= 25000 {
		fmt.Printf("Classification: Average Salary")
	} else if employeeSalary < 25000 {
		fmt.Printf("Classification: Entry Level Salary")
	}

}