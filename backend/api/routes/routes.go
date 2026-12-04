package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/ziadhanii/realworld-go-vue/backend/api/handlers"
)

// Setup registers all application routes on the Fiber instance.
func Setup(app *fiber.App) {
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World")
	})

	api := app.Group("/api")
	api.Get("/health", handlers.HealthCheck)
}
