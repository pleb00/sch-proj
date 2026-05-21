package controllers

import (
	"go-rest-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetUsers(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, models.Users)
}

func PostUsers(c *gin.Context) {
	var newUser models.User
	if err := c.BindJSON(&newUser); err != nil {
		return
	}
	models.Users = append(models.Users, newUser)
	c.IndentedJSON(http.StatusCreated, newUser)
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	for index, user := range models.Users {
		if user.ID == id {
			var updatedUser models.User
			if err := c.BindJSON(&updatedUser); err != nil {
				return
			}

			updatedUser.ID = id
			models.Users[index] = updatedUser
			c.IndentedJSON(http.StatusOK, updatedUser)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "user not found"})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	for index, user := range models.Users {
		if user.ID == id {
			models.Users = append(models.Users[:index], models.Users[index+1:]...)
			c.IndentedJSON(http.StatusOK, gin.H{"message": "user deleted"})
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "user not found"})
}
