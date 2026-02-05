package api

import (
	"attendance/controllers"
	"log"

	"github.com/gofiber/fiber/v2"
)

func MainAPI(app *fiber.App) {
	log.Println("Mounting API routes under /api")

	apiGroup := app.Group("/api")

	apiGroup.Use(controllers.BasicAuthMiddleware)
	log.Println("Applied BasicAuth middleware to /api group")

	RegisterRoutes(apiGroup)
	log.Println("API routes registered")

}
