package controller

import (
	"database/sql"
	"strconv"
	"employee-management-system/models"
	"employee-management-system/service"
	"github.com/gofiber/fiber/v2"	
)

type EmployeeController struct {
	service *service.EmployeeService
}

func NewEmployeeController(s *service.EmployeeService) *EmployeeController{
	return &EmployeeController{
		service: s,
	}
}


// Create employee
func (ctrl *EmployeeController) CreateEmployee(c *fiber.Ctx) error {
	var employee models.Employee

	if err := c.BodyParser(&employee); err != nil {
		return c.Status(400).JSON(fiber.Map {
			"error": "Invalid JSON",
		})
	}

	if err := ctrl.service.Create(&employee); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create employee",
		})
	}

	return c.Status(201).JSON(employee)
}


// Get all employees
func (ctrl *EmployeeController) GetEmployees(c *fiber.Ctx) error {
	employees, err := ctrl.service.GetAll()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch employees",
		})
	}

	return c.JSON(employees)
}


// Get employee by ID
func(ctrl *EmployeeController) GetEmployeeByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid employee ID",
		})
	}

	employee, err := ctrl.service.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{
				"error": "Employee not found",
			})
		}

		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to fetch employee",
		})
	}

	return c.JSON(employee)
}


// Update employee
func (ctrl *EmployeeController) UpdateEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid employee ID",
		})
	}

	var employee models.Employee

	if err := c.BodyParser(&employee); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid JSON",
		})
	}

	employee.ID = id

	updated, err := ctrl.service.Update(&employee)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to update employee",
		})
	}

	if !updated {
		return c.Status(404).JSON(fiber.Map{
			"error": "Employee not found",
		})
	}

	return c.JSON(employee)
}


// Delete employee
func (ctrl *EmployeeController) DeleteEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid employee ID",
		})
	}

	deleted, err := ctrl.service.Delete(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to delete employee",
		})
	}

	if !deleted {
		return c.Status(404).JSON(fiber.Map{
			"error": "Employee not found",
		})
	}
	
	return c.SendStatus(204)
}