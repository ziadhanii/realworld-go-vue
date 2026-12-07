package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/ziadhanii/realworld-go-vue/backend/api/config"
	"github.com/ziadhanii/realworld-go-vue/backend/api/database"
	_ "github.com/ziadhanii/realworld-go-vue/backend/api/docs"
	"github.com/ziadhanii/realworld-go-vue/backend/api/routes"
)

// @title RealWorld Social App API
// @version 1.0
// @description Backend API for RealWorld Vue + Golang Social App.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	if err := database.Connect(cfg.MongoURI, cfg.MongoDB); err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := database.Disconnect(); err != nil {
			log.Printf("error disconnecting MongoDB: %v", err)
		}
	}()

	app := fiber.New()
	app.Use(cors.New())

	routes.Setup(app, cfg)

	// swagger docs link
	log.Printf("Swagger docs available at http://localhost:%s/swagger/index.html", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
