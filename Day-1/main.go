package main

import "fmt"

type Employee struct {
		ID int
		Name string
		Salary float64
		Department string
	}

func displayEmployee(e Employee){
		fmt.Println(e.ID)
		fmt.Println(e.Name)
		fmt.Println(e.Salary)
		fmt.Println(e.Department)
	}

func updateSalary(){
// Change Salary to 65000
}

func main() {
	

	employee1 := Employee{
		ID: 1,
		Name: "Hrishi",
		Salary: 25000,
		Department: "JIOCX",
	}

	displayEmployee(employee1)

}
