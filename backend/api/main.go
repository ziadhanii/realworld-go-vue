package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/ziadhanii/realworld-go-vue/backend/api/config"
	"github.com/ziadhanii/realworld-go-vue/backend/api/database"
	"github.com/ziadhanii/realworld-go-vue/backend/api/routes"
)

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

	routes.Setup(app)

	log.Fatal(app.Listen(":" + cfg.Port))
}
