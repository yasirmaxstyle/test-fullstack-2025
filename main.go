package main

import (
	"fmt"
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

	// factorial test
	for i := 0; i <= 10; i++ {
		fmt.Println("f(", i, ") =", utils.F(i))
	}

	app.Listen(":8080")
}
