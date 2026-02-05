package controllers

import (
    "attendance/database"
    "attendance/models"
    "fmt"
    "math/rand"
    "time"

    "github.com/gofiber/fiber/v2"
    "golang.org/x/crypto/bcrypt"
)

func RegisterStudent(c *fiber.Ctx) error {
    var body models.RegisterStudentRequest
    if err := c.BodyParser(&body); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
    }

    if body.Email == "" || body.Password == "" {
        return c.Status(400).JSON(fiber.Map{"error": "Required fields missing"})
    }

    // Auto-generate student ID
    rand.Seed(time.Now().UnixNano())
    randomNumber := rand.Intn(9000) + 1000
    schoolID := fmt.Sprintf("2026%04d", randomNumber)

    hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "Failed to hash password"})
    }

    user := models.User{
        SchoolID:  schoolID,
        FirstName: body.FirstName,
        LastName:  body.LastName,
        Email:     body.Email,
        Password:  string(hash),
        Role:      "student",
        Course:    body.Course,
        Year:      body.Year,
        Section:   body.Section,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }

    // Call stored procedure
    err = database.DB.QueryRow(
        "SELECT sp_register($1,$2,$3,$4,$5,$6,$7,$8,$9)",
        user.SchoolID, user.FirstName, user.LastName, user.Email, user.Password,
        user.Role, user.Course, user.Year, user.Section,
    ).Scan(&user.ID)

    if err != nil {
        fmt.Println("DB error creating user:", err)
        return c.Status(500).JSON(fiber.Map{"error": "Failed to create user"})
    }

    user.Password = "" 
    return c.JSON(fiber.Map{
        "message": "Student registered successfully",
        "user":    user,
    })
}
