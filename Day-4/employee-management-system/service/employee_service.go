package service

import "employee-management-system/models"

// Repository interface
type EmployeeRepository interface {
	Create(employee *models.Employee) error
	GetAll() ([]models.Employee, error)
	GetByID(id int) (models.Employee, error)
	Update(employee *models.Employee) (bool, error)
	Delete(id int) (bool, error)
}

// Service structure
type EmployeeService struct{
	repo EmployeeRepository
}

// Constructor
func NewEmployeeService(repo EmployeeRepository) *EmployeeService {
	return &EmployeeService{
		repo: repo,
	}
}

// Create employee
func (s *EmployeeService) Create(employee *models.Employee) error {
	return s.repo.Create(employee)	
}

//Get all employees
func (s *EmployeeService) GetAll() ([]models.Employee, error) {
	return s.repo.GetAll()
}

// Get employee by ID
func (s *EmployeeService) GetByID(id int) (models.Employee, error) {
	return s.repo.GetByID(id)
}

// Update employee
func (s *EmployeeService) Update(employee *models.Employee) (bool, error) {
	return s.repo.Update(employee)
}

// Delete employee
func (s *EmployeeService) Delete(id int) (bool, error) {
	return s.repo.Delete(id)
}