package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/pranavpatil6/db"
	"github.com/pranavpatil6/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env err")
	}

	db.ConnectDb()

	app := fiber.New()


	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("hi")
	})

	routes.SetupRoutes(app)

	log.Fatal(app.Listen(":3000"))
}