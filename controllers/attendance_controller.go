package controllers

import (
	"go-rest-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAttendances(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, models.Attendances)
}

func PostAttendances(c *gin.Context) {
	var newAttendance models.Attendance
	if err := c.BindJSON(&newAttendance); err != nil {
		return
	}
	models.Attendances = append(models.Attendances, newAttendance)
	c.IndentedJSON(http.StatusCreated, newAttendance)
}

func GetAttendanceByID(c *gin.Context) {
	id := c.Param("id")
	for _, attendance := range models.Attendances {
		if attendance.ID == id {
			c.IndentedJSON(http.StatusOK, attendance)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"error": "Attendance not found"})
}
