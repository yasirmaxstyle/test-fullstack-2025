package router

import (
	"test-fullstack-2025/controller"

	"github.com/gofiber/fiber/v3"
)

func Router(r fiber.Router) {
	uc := &controller.UserController{}
	r.Post("/register", uc.Register)
	r.Post("/login", uc.Login)
}
