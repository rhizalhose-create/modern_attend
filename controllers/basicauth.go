package controllers

import (
	"attendance/database"
	"encoding/base64"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

func BasicAuthMiddleware(c *fiber.Ctx) error {

	authHeader := c.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Basic ") {
		log.Println("BasicAuth: missing Authorization header or not Basic")
		return c.Status(401).JSON(fiber.Map{"error": "Missing basic auth credentials"})
	}

	// Decode Base64
	encoded := authHeader[len("Basic "):]
	decodedBytes, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid basic auth encoding"})
	}


	parts := strings.SplitN(string(decodedBytes), ":", 2)
	if len(parts) != 2 {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid basic auth format"})
	}
	username := parts[0]
	password := parts[1]


	var dbUser struct {
		Username string `db:"username"`
		Password string `db:"password"`
	}
	query := "SELECT username, password FROM api_users WHERE username=$1"
	err = database.DB.Get(&dbUser, query, username)
	if err != nil {
		log.Printf("BasicAuth DB error for username=%s: %v", username, err)
		return c.Status(401).JSON(fiber.Map{"error": "Invalid username or password"})
	}

	// Compare password gamit bcrypt
	err = bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(password))
	if err != nil {
		log.Printf("BasicAuth: invalid password for username=%s", username)
		return c.Status(401).JSON(fiber.Map{"error": "Invalid username or password"})
	}

	// Auth success, proceed sa next handler
	log.Printf("BasicAuth: authenticated username=%s", username)
	return c.Next()
}
