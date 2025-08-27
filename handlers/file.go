package handlers

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/pranavpatil6/db"
	"github.com/pranavpatil6/models"
	"gorm.io/gorm"
)

const maxFileSize = 10 << 20 

func UploadFile(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "File is required"})
	}
	if file.Size > maxFileSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "File too large (max 10 MB)"})
	}

	ext := filepath.Ext(file.Filename)
	if ext == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "File extension required"})
	}
	

	uploadDir := "./uploads"
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.Mkdir(uploadDir, os.ModePerm)
	}

	fileID := uuid.New()

	
	filePath := filepath.Join(uploadDir, fmt.Sprintf("%s_%s", fileID.String(), file.Filename))

	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	out, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err = io.Copy(out, src); err != nil {
		return err
	}

	newFile := models.File{
		ID:         fileID,
		FileName:   file.Filename,
		FilePath:   filePath,
		FileType:   file.Header.Get("Content-Type"),
		FileSize:   file.Size,
		UploadedBy: uuid.New(), // Stub: replace with real user from auth context if needed
		CreatedAt:  time.Now(),
	}

	
	if err := db.DB.Create(&newFile).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "DB error"})
	}
	return c.Status(fiber.StatusCreated).JSON(newFile)
}


func ListFiles(c *fiber.Ctx) error {
	var files []models.File
	db.DB.Find(&files)
	return c.JSON(files)
}


func GetFile(c *fiber.Ctx) error {
	id := c.Params("id")
	var file models.File
	if err := db.DB.First(&file, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "File not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "DB error"})
	}
	return c.JSON(file)
}


func DownloadFile(c *fiber.Ctx) error {
	id := c.Params("id")
	var file models.File
	if err := db.DB.First(&file, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "File not found"})
	}
	return c.Download(file.FilePath, file.FileName)
}

func DeleteFile(c *fiber.Ctx) error {
	id := c.Params("id")
	var file models.File
	if err := db.DB.First(&file, "id = ?", id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "File not found"})
	}
	
	if err := os.Remove(file.FilePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete file from disk"})
	}
	db.DB.Delete(&file)
	return c.JSON(fiber.Map{"message": "File deleted successfully"})
}
