package models


    type RegisterStudentRequest struct {
        SchoolID  string `json:"school_id"`
        FirstName string `json:"first_name"`
        LastName  string `json:"last_name"`
        Email     string `json:"email"`
        Password  string `json:"password"`
        Course    string `json:"course"`
        Year      int    `json:"year"`
        Section   string `json:"section"`
    }