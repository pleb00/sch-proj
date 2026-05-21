package models

type Book struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

// Simulated database
var Books = []Book{
	{ID: "1", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald"},
	{ID: "2", Title: "To Kill a Mockingbird", Author: "Harper Lee"},
	{ID: "3", Title: "1984", Author: "George Orwell"},
	{ID: "4", Title: "Pride and Prejudice", Author: "Jane Austen"},
}
