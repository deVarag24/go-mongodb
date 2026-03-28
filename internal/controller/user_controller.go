package controller

import (
	"github.com/deVarag24/go-mongodb/internal/model"
	"github.com/deVarag24/go-mongodb/internal/repositories"
	"github.com/gofiber/fiber/v2"
)

type UserController interface {
	GetUserById(ctx *fiber.Ctx) error
	CreateUser(ctx *fiber.Ctx) error
	DeleteUser(ctx *fiber.Ctx) error
}

type userController struct {
	repo repositories.UserRepository
}

func NewUserController(repo repositories.UserRepository) UserController {
	return &userController{
		repo: repo,
	}
}

func (c *userController) GetUserById(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	user, err := c.repo.GetUserById(id)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	return ctx.JSON(user)
}

func (c *userController) CreateUser(ctx *fiber.Ctx) error {
	var user struct {
		Name   string `json:"name"`
		Gender string `json:"gender"`
		Age    int    `json:"age"`
	}

	if err := ctx.BodyParser(&user); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	newUser, err := c.repo.CreateUser(model.User{
		Name:   user.Name,
		Gender: user.Gender,
		Age:    user.Age,
	})
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create user",
		})
	}

	return ctx.JSON(newUser)
}

func (c *userController) DeleteUser(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := c.repo.DeleteUser(id)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	return ctx.JSON(fiber.Map{
		"message": "User deleted successfully",
	})
}
