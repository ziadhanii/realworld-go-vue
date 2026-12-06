package routes

import (
	swaggo "github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
	"github.com/ziadhanii/realworld-go-vue/backend/api/config"
	"github.com/ziadhanii/realworld-go-vue/backend/api/handlers"
	"github.com/ziadhanii/realworld-go-vue/backend/api/middleware"
	"github.com/ziadhanii/realworld-go-vue/backend/api/validation"
)

func Setup(app *fiber.App, cfg *config.Config) {
	app.Get("/swagger/*", swaggo.HandlerDefault)

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World")
	})

	authHandler := handlers.NewAuthHandler(cfg)

	api := app.Group("/api")
	api.Get("/health", handlers.HealthCheck)

	auth := api.Group("/auth")
	auth.Post("/signup", validation.ValidateUser, authHandler.SignUp)
	auth.Post("/signin", validation.ValidateSignIn, authHandler.SignIn)

	users := api.Group("/users", middleware.AuthRequired(cfg))
	users.Get("/:id", handlers.GetUserByID)
	users.Put("/:id", validation.ValidateUpdateUser, handlers.UpdateUser)
}
