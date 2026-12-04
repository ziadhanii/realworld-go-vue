package main

import (
	"Server/database"
	"log"

	"github.com/gofiber/fiber/v3"
)

func main() {
	if err := database.Connect(); err != nil {
		log.Fatal(err)
	}

	app := fiber.New()

	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, World")
	})

	log.Fatal(app.Listen(":3000"))
}
