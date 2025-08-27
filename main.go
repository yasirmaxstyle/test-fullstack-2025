package main

import (
	"test-fullstack-2025/controller"
	"test-fullstack-2025/models"
	"test-fullstack-2025/router"
	"test-fullstack-2025/utils"

	"github.com/gofiber/fiber/v3"
)

func main() {
	app := fiber.New()
	redis := utils.RedisClient()

	userService := models.NewUserService(redis)
	controller.NewUserController(userService)

	router.Router(app)

	app.Listen(":8080")
}
