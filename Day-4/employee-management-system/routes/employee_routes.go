package routes

import (
	"employee-management-system/controller"
	"github.com/gofiber/fiber/v2"
)

func RegisterEmployeeRoutes(app *fiber.App, ctrl *controller.EmployeeController)  {
	employees := app.Group("/employees")

	employees.Post("/", ctrl.CreateEmployee)
	employees.Get("/", ctrl.GetEmployees)
	employees.Get("/:id", ctrl.GetEmployeeByID)
	employees.Put("/:id", ctrl.UpdateEmployee)
	employees.Delete("/:id", ctrl.DeleteEmployee)
	
}