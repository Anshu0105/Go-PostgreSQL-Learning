package models

type Employee struct{
	ID 		int			`json:"id"`
	Name 	string		`json:"name"`
	Email	string		`json:"email"`
	Salary	float64		`json:"salary"`
	Department	string	`json:"department"`
}