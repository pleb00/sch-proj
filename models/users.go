package models

type User struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	DateOfBirth string `json:"date_of_birth"`
}

var Users = []User{
	{ID: "1", Name: "Alice", Email: "alice@example.com", DateOfBirth: "1990-01-01"},
}
