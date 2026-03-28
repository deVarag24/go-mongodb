package main

import (
	"log"
	"os"

	"github.com/deVarag24/go-mongodb/internal/config"
	"github.com/deVarag24/go-mongodb/internal/controller"
	"github.com/deVarag24/go-mongodb/internal/repositories"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("No .env file found, using system env")
	}

	dbUrl := os.Getenv("DB_URL")
	dbName := "go-mongodb"

	config.ConnectDB(dbUrl, dbName)

	db := config.GetDB()
	userRepo := repositories.NewUserRepository(db)
	userController := controller.NewUserController(userRepo)

	app := fiber.New()

	app.Get("/users/:id", userController.GetUserById)
	app.Post("/users", userController.CreateUser)
	app.Delete("/users/:id", userController.DeleteUser)

	app.Listen(":3000")
}
