package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/username/backend-ass/internal/handler"
	"github.com/username/backend-ass/internal/middleware"
)

func SetupRoutes(app *fiber.App, userHandler *handler.UserHandler) {
	app.Use(middleware.RequestLogger())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "healthy"})
	})

	users := app.Group("/users")
	users.Post("/", userHandler.CreateUser)
	users.Get("/", userHandler.ListUsers)
	users.Get("/:id", userHandler.GetUser)
	users.Put("/:id", userHandler.UpdateUser)
	users.Delete("/:id", userHandler.DeleteUser)
}
