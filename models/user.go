package models

import "time"

type User struct {
    ID         uint      `json:"id"`
    SchoolID   string    `json:"school_id"`
    FirstName  string    `json:"first_name"`
    LastName   string    `json:"last_name"`
    Email      string    `json:"email"`
    Password   string    `json:"-"`
    Role       string    `json:"role"` 
    Course     string    `json:"course,omitempty"`
    Year       int       `json:"year,omitempty"`
    Section    string    `json:"section,omitempty"`
    Department string    `json:"department,omitempty"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
}
