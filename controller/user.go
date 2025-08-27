package controller

import (
	"test-fullstack-2025/models"

	"github.com/gofiber/fiber/v3"
)

type UserController struct {
	service *models.UserService
}

func NewUserController(us *models.UserService) *UserController {
	return &UserController{service: us}
}

func (ctrl *UserController) Register(c fiber.Ctx) error {
	var u models.User
	if err := c.Bind().Body(&u); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request")
	}
	if u.Realname == "" || u.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "real name and password required")
	}

	err := ctrl.service.Register(&u)
	if err != nil {
		if err == fiber.ErrInternalServerError {
			return fiber.NewError(fiber.StatusInternalServerError, "internal server error")
		}
		if err == fiber.ErrConflict {
			return fiber.NewError(fiber.StatusConflict, "user already exist")
		}
	}

	return c.SendString("registration successful")
}

func (ctrl *UserController) Login(c fiber.Ctx) error {
	var u models.User
	if err := c.Bind().Body(&u); err != nil {
		fiber.NewError(fiber.StatusBadRequest, "invalid request")
	}
	if u.Realname == "" || u.Password == "" {
		fiber.NewError(fiber.StatusBadRequest, "real name and password required")
	}

	err := ctrl.service.Login(&u)
	if err != nil {
		if err == fiber.ErrUnauthorized {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid credentials")
		}
		if err == fiber.ErrInternalServerError {
			return fiber.NewError(fiber.StatusInternalServerError, "internal server error")
		}
	}

	return c.SendString("login successful")
}
