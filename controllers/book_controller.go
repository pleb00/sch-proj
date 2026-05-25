package controllers

import (
	"go-rest-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetBooks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, models.Books)
}

func GetBookByID(c *gin.Context) {
	id := c.Param("id")
	for _, book := range models.Books {
		if book.ID == id {
			c.IndentedJSON(http.StatusOK, book)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "book not found"})
}

func PostBooks(c *gin.Context) {
	var newBook models.Book
	if err := c.BindJSON(&newBook); err != nil {
		return
	}
	models.Books = append(models.Books, newBook)
	c.IndentedJSON(http.StatusCreated, newBook)
}

func UpdateBook(c *gin.Context) {
	id := c.Param("id")

	for index, book := range models.Books {
		if book.ID == id {
			var updatedBook models.Book
			if err := c.BindJSON(&updatedBook); err != nil {
				return
			}

			updatedBook.ID = id
			models.Books[index] = updatedBook
			c.IndentedJSON(http.StatusOK, updatedBook)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "book not found"})
}

func DeleteBook(c *gin.Context) {
	id := c.Param("id")

	for index, book := range models.Books {
		if book.ID == id {
			models.Books = append(models.Books[:index], models.Books[index+1:]...)
			c.IndentedJSON(http.StatusOK, gin.H{"message": "book deleted"})
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "book not found"})
}
