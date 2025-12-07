package main

import (
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// User struct represents a user with basic information
type User struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	ProfilePicURL string `json:"profilePicURL"`
}

// In-memory storage for users and a mutex for thread-safe access
var (
	users     []User
	currentID int = 1
	mu        sync.Mutex
)

// seedData populates the in-memory storage with initial users
func seedData() {
	mu.Lock()
	defer mu.Unlock()

	users = []User{
		{ID: currentID, Name: "Kan Sudlhor", Description: "Dev", ProfilePicURL: "https://i.pinimg.com/736x/eb/a2/e8/eba2e8fd24150388191027f88837cd81.jpg"},
		{ID: currentID + 1, Name: "Kan Again", Description: "TA", ProfilePicURL: "https://i1.sndcdn.com/artworks-mPUhDPBG0I0fypms-g0FoEg-t500x500.jpg"},
	}
	currentID += 2 // Increment currentID to reflect the seeded users
}

func main() {
	// Seed initial data
	seedData()

	app := fiber.New()

	// Middleware
	app.Use(cors.New())   // Enable CORS for all origins
	app.Use(logger.New()) // Enable request logging to console

	// Rate limiter: 100 requests per minute per IP
	app.Use(limiter.New(limiter.Config{
		Max:        100,             // Maximum number of requests
		Expiration: 1 * time.Minute, // Time window (1 minute)
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() // Use IP address as the key
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many requests, please try again later",
			})
		},
	}))

	// API Grouping
	api := app.Group("/api")

	// Routes for /api/users
	api.Get("/users", getUsers)
	api.Get("/users/:id", getUser)
	api.Post("/users", createUser)
	api.Put("/users/:id", updateUser)
	api.Delete("/users/:id", deleteUser)

	// Start server
	log.Fatal(app.Listen(":3000"))
}

// getUsers returns all users
func getUsers(c *fiber.Ctx) error {
	mu.Lock()
	defer mu.Unlock()
	return c.JSON(users)
}

// getUser returns a single user by ID
func getUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid user ID")
	}

	mu.Lock()
	defer mu.Unlock()

	for _, user := range users {
		if user.ID == id {
			return c.JSON(user)
		}
	}

	return c.Status(fiber.StatusNotFound).SendString("User not found")
}

// createUser creates a new user
func createUser(c *fiber.Ctx) error {
	newUser := new(User)

	if err := c.BodyParser(newUser); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}

	// Basic validation
	if newUser.Name == "" || newUser.Description == "" || newUser.ProfilePicURL == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Name, Description, and ProfilePicURL are required")
	}

	mu.Lock()
	defer mu.Unlock()

	// Assign a new unique ID
	newUser.ID = currentID
	currentID++
	users = append(users, *newUser)

	return c.Status(fiber.StatusCreated).JSON(newUser)
}

// updateUser updates an existing user
func updateUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid user ID")
	}

	updatedUser := new(User)
	if err := c.BodyParser(updatedUser); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}

	mu.Lock()
	defer mu.Unlock()

	for i, user := range users {
		if user.ID == id {
			// Update fields
			users[i].Name = updatedUser.Name
			users[i].Description = updatedUser.Description
			users[i].ProfilePicURL = updatedUser.ProfilePicURL
			return c.JSON(users[i])
		}
	}

	return c.Status(fiber.StatusNotFound).SendString("User not found")
}

// deleteUser deletes a user by ID
func deleteUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid user ID")
	}

	mu.Lock()
	defer mu.Unlock()

	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...) // Remove the user
			return c.SendStatus(fiber.StatusNoContent)
		}
	}

	return c.Status(fiber.StatusNotFound).SendString("User not found")
}
