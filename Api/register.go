package api

import (
    "attendance/controllers"
    "github.com/gofiber/fiber/v2"
	"fmt"
)

func RegisterRoutes(app fiber.Router) {
    fmt.Println("RegisterRoutes function called")
    app.Post("register", controllers.RegisterStudent)
}
