package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/pranavpatil6/handlers"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	files := api.Group("/files")
	files.Post("/upload", handlers.UploadFile)
	files.Get("/", handlers.ListFiles)
	files.Get("/:id", handlers.GetFile)
	files.Get("/download/:id", handlers.DownloadFile)
	files.Delete("/:id", handlers.DeleteFile)
}
