package main

import (
	"attendance/controllers"
	"attendance/database"
	"flag"

	"log"

	"github.com/gofiber/fiber/v2"
	logger "github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
    env := flag.String("env", "", "Environment: must be 'postgres'")
    flag.Parse()

    if *env != "postgres" {
        log.Fatal("Environment must be 'postgres'")
    }

    log.Printf("Environment: %s", *env)

    database.Connect() // or Connect(*env) depende sa setup mo

    app := fiber.New()

    // HTTP request logger middleware (prints requests to terminal)
    app.Use(logger.New())
    app.Post("/register", controllers.RegisterStudent)

    port := database.GetPort()
    log.Printf("Server running on port: %s", port)

    log.Fatal(app.Listen(":" + port))
}
