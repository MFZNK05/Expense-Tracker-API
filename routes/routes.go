package routes

import (
	"fmt"
	"log"
	"strconv"

	"github.com/Faizan2005/Expense-Tracker-Go/middleware"
	"github.com/Faizan2005/Expense-Tracker-Go/models"
	"github.com/Faizan2005/Expense-Tracker-Go/utils"
	"github.com/gofiber/fiber/v2"
)

type APIServer struct {
	listenAddr string
	storage    models.Storage
	account    models.Account
}

func NewAPIServer(listenAddr string, storage models.Storage, account models.Account) *APIServer {
	return &APIServer{
		listenAddr: listenAddr,
		storage:    storage,
		account:    account,
	}
}

func (s *APIServer) Run() {
	app := fiber.New()

	api1 := app.Group("/expenses", middleware.JWTMiddleware)
	api2 := app.Group("/users", middleware.JWTMiddleware)
	api3 := app.Group("/categories", middleware.JWTMiddleware)

	api1.Get("/", s.handleGetExpenses)
	api1.Post("/", s.handleCreateExpense)

	api1.Get("/:id", s.handleGetExpensebyID)
	api1.Put("/:id", s.handleUpdateExpense)
	api1.Delete("/:id", s.handleDeleteExpense)
	app.Get("/expenses", s.handleGetExpensesbyCategory)

	app.Post("/register", s.handleCreateUserAccount)
	app.Post("/login", s.handleLoginUserAccount)

	api2.Get("/:id", s.handleGetUserDetails)
	api2.Delete("/:id", s.handleDeleteUserDetails)

	api3.Post("/", s.handleCreateCategory)
	api3.Delete("/:id", s.handleDeleteCategory)

	fmt.Printf("Server running on port %s\n", s.listenAddr)

	err := app.Listen(s.listenAddr)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func (s *APIServer) handleGetExpenses(c *fiber.Ctx) error {
	expenses, err := s.storage.GetExpenses()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(expenses)
}

func (s *APIServer) handleCreateExpense(c *fiber.Ctx) error {
	var e models.Expense

	if err := c.BodyParser(&e); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if e.CategoryID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "category_id required"})
	}
	if err := s.storage.CreateExpense(&e); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(e)
}

func (s *APIServer) handleGetExpensebyID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid expense ID"})
	}

	e, err := s.storage.GetExpenseByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Expense not found"})
	}

	return c.JSON(e)
}

func (s *APIServer) handleGetExpensesbyCategory(c *fiber.Ctx) error {
	categoryName := c.Query("category")

	if categoryName == "" {
		expenses, err := s.storage.GetExpenses()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(expenses)
	}

	expenses, err := s.storage.GetExpensesbyCategory(categoryName)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Expense not found"})
	}

	return c.JSON(expenses)
}

func (s *APIServer) handleUpdateExpense(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid expense ID"})
	}

	var e models.Expense
	if err := c.BodyParser(&e); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	e.ID = id

	err = s.storage.UpdateExpense(&e)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Expense not found"})
	}

	return c.JSON(e)
}

func (s *APIServer) handleDeleteExpense(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid expense ID"})
	}

	err = s.storage.DeleteExpense(id)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(204)
}

func (s *APIServer) handleCreateUserAccount(c *fiber.Ctx) error {
	var u models.User

	if err := c.BodyParser(&u); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	err := s.account.CreateUserAccount(&u)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(u)
}

func (s *APIServer) handleLoginUserAccount(c *fiber.Ctx) error {
	var user models.LoginUser

	if err := c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	dbuser, err := s.account.LoginUserAccount(&user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	TokenString, err := utils.CreateToken(dbuser)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"token":   "Bearer " + TokenString, // Add "Bearer " prefix
		"message": "Login successful",
	})

}

func (s *APIServer) handleGetUserDetails(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	user, _ := s.account.GetUserDetails(id)

	return c.JSON(user)
}

func (s *APIServer) handleDeleteUserDetails(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))

	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	err = s.account.DeleteUserDetails(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(204)
}

func (s *APIServer) handleCreateCategory(c *fiber.Ctx) error {
	var category models.Category

	err := c.BodyParser(&category)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	err = s.storage.CreateCategory(&category)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(&category)
}

func (s *APIServer) handleDeleteCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid expense ID"})
	}

	err = s.storage.DeleteCategory(id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(204)
}
