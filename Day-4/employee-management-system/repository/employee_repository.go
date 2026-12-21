package repository

import (
	"database/sql"
	"employee-management-system/models"
)

type EmployeeRepository struct {
	DB *sql.DB
}

func NewEmployeeRepository(db *sql.DB) *EmployeeRepository {
	return &EmployeeRepository{
		DB: db,
	}
}

// Create new employee
func (r *EmployeeRepository) Create(employee *models.Employee) error {
	query := `
	INSERT INTO employees (name, email, salary, department)
	VALUES ($1, $2, $3, $4) 
	RETURNING id
	`
	return r.DB.QueryRow(
		query,
		employee.Name,
		employee.Email,
		employee.Salary,
		employee.Department,
	).Scan(&employee.ID)
}

// Get all employees
func (r *EmployeeRepository) GetAll() ([]models.Employee, error) {
	query := `
		SELECT id, name, email, salary, department
		FROM employees
		`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var employees []models.Employee

	for rows.Next() {
		var employee models.Employee

		err := rows.Scan(
			&employee.ID,
			&employee.Name,
			&employee.Email,
			&employee.Salary,
			&employee.Department,
		)

		if err != nil {
			return nil, err
		}

		employees = append(employees, employee)
	}
	return employees, nil
}

// Get employee by ID
func (r *EmployeeRepository) GetByID(id int) (models.Employee, error) {
	var employee models.Employee

	query := `
	SELECT id, name, email, salary, department
	FROM employees
	WHERE id = $1
	`

	err := r.DB.QueryRow(query, id).Scan(
		&employee.ID,
		&employee.Name,
		&employee.Email,
		&employee.Salary,
		&employee.Department,
	)

	return employee, err
}

// Update employee
func (r *EmployeeRepository) Update(employee *models.Employee) (bool, error) {
	query := `
		UPDATE employees
		SET name = $1,
			email = $2,
			salary = $3,
			department = $4,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
		`

	result, err := r.DB.Exec(
		query,
		employee.Name,
		employee.Email,
		employee.Salary,
		employee.Department,
		employee.ID,
	)

	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}

// Delete employee
func (r *EmployeeRepository) Delete(id int) (bool, error) {
	query := `DELETE FROM employees WHERE id = $1`

	result, err := r.DB.Exec(query, id)
	if err != nil {
		return false, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}
