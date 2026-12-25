package main

import (
	"employee-management-system/config"
	"employee-management-system/controller"
	"employee-management-system/repository"
	"employee-management-system/routes"
	"employee-management-system/service"

	"github.com/gofiber/fiber/v2"
	"log"
)

func main() {
	// Connect to PostgreSQL
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	// Initialize Fiber
	app := fiber.New()

	// Initialize application layers
	employeeRepo := repository.NewEmployeeRepository(db)
	employeeService := service.NewEmployeeService(employeeRepo)
	employeeController := controller.NewEmployeeController(employeeService)

	// Register routes
	routes.RegisterEmployeeRoutes(app, employeeController)

	// Root endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Employee Management API is running")
	})

	// Start server
	log.Fatal(app.Listen(":3000"))
}



// package main

// import (
// 	"employee-management-system/config"
// 	"employee-management-system/models"
// 	"fmt"
// 	"log"
// 	"strconv"

// 	"database/sql"

// 	"github.com/gofiber/fiber/v2"
// )

// func main() {
// 	fmt.Println("Employee Management System")
// 	db, err := config.ConnectDB()
// 	if err != nil {
// 		log.Fatal("Database Connection failed: ", err)
// 	}
// 	defer db.Close()

// 	fmt.Println("PostgreSQL Connected Successfully!")

// 	app := fiber.New()

// 	app.Get("/", func(c *fiber.Ctx) error {
// 		return c.SendString("Employee Management API is running")
// 	})

// 	app.Post("/employees", func(c *fiber.Ctx) error {
// 		var employee models.Employee
// 		if err := c.BodyParser(&employee); err != nil {
// 			return c.Status(400).SendString("Invalid JSON")
// 		}
// 		// return c.JSON(employee)
// 		query := `INSERT INTO employees (name, email, salary, department)
// 					VALUES ($1, $2, $3, $4) 
// 					RETURNING id`

// 		err := db.QueryRow(query,
// 			employee.Name,
// 			employee.Email,
// 			employee.Salary,
// 			employee.Department,
// 		).Scan(&employee.ID)

// 		if err != nil {
// 			return c.Status(500).SendString("Failed to create employee")
// 		}

// 		return c.Status(201).JSON(employee)
// 	})

// 	app.Get("/employees", func(c *fiber.Ctx) error {
// 		rows, err := db.Query("SELECT id, name, email, salary, department FROM employees")
// 		if err != nil {
// 			return c.Status(5000).SendString("Failed to fetch employees")
// 		}
// 		defer rows.Close()

// 		var employees []models.Employee

// 		for rows.Next() {
// 			var employee models.Employee

// 			err := rows.Scan(
// 				&employee.ID,
// 				&employee.Name,
// 				&employee.Email,
// 				&employee.Salary,
// 				&employee.Department,
// 			)

// 			if err != nil {
// 				return c.Status(500).SendString("Failed to scan employee")
// 			}

// 			employees = append(employees, employee)
// 		}

// 		return c.JSON(employees)
// 	})

// 	app.Get("/employees/:id", func(c *fiber.Ctx) error {
// 		id := c.Params("id")

// 		var employee models.Employee

// 		query := `SELECT id, name, email, salary, department FROM employees WHERE id = $1`

// 		err := db.QueryRow(query, id).Scan(
// 			&employee.ID,
// 			&employee.Name,
// 			&employee.Email,
// 			&employee.Salary,
// 			&employee.Department,
// 		)

// 		if err == sql.ErrNoRows {
// 			return c.Status(404).SendString("Employee not found")
// 		}

// 		if err != nil {
// 			return c.Status(500).SendString("Failed to fetch employee")
// 		}

// 		return c.JSON(employee)
// 	})

// 	app.Put("/employees/:id", func(c *fiber.Ctx) error {
// 		id := c.Params("id")

// 		var employee models.Employee

// 		if err := c.BodyParser(&employee); err != nil {
// 			return c.Status(400).SendString("Invalid JSON")
// 		}

// 		employee.ID, err = strconv.Atoi(id)
// 		if err != nil {
// 			return c.Status(400).SendString("Invalid Employee ID")
// 		}

// 		query := `UPDATE employees 
// 				SET name=$1, email= $2, salary=$3, department=$4, updated_at=CURRENT_TIMESTAMP 
// 				WHERE id=$5`

// 		result, err := db.Exec(query,
// 			employee.Name,
// 			employee.Email,
// 			employee.Salary,
// 			employee.Department,
// 			id,
// 		)

// 		if err != nil {
// 			return c.Status(500).SendString("Failed to update employee")
// 		}

// 		rowsAffected, err := result.RowsAffected()
// 		if err != nil {
// 			return c.Status(500).SendString("Failed to check update result")
// 		}

// 		if rowsAffected == 0 {
// 			return c.Status(404).SendString("Employee not found")
// 		}

// 		return c.JSON(employee)
// 	})

// 	app.Delete("/employees/:id", func(c *fiber.Ctx) error {
// 		id := c.Params("id")

// 		query := `DELETE FROM employees WHERE id=$1`

// 		result, err := db.Exec(query, id)
// 		if err != nil {
// 			return c.Status(500).SendString("Failed to delete employee")
// 		}

// 		rowsAffected, err := result.RowsAffected()
// 		if err != nil {
// 			return c.Status(500).SendString("Failed to check deletion result")
// 		}

// 		if rowsAffected == 0 {
// 			return c.Status(404).SendString("Employee not found")
// 		}

// 		return c.SendStatus(204)
// 	})

// 	if err := app.Listen("127.0.0.1:3000"); err != nil {
// 		log.Fatal(err)
// 	}

// }
