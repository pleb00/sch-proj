package routes

import (
	"go-rest-api/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "OK"})
	})

	// Versioning your API is a "pro move"
	v1 := r.Group("/api/v1")
	{
		// Book Routes
		bookRoutes := v1.Group("/books")
		{
			bookRoutes.GET("/", controllers.GetBooks)
			bookRoutes.POST("/", controllers.PostBooks)
			bookRoutes.PUT("/:id", controllers.UpdateBook)
			bookRoutes.DELETE("/:id", controllers.DeleteBook)
		}

		// User Routes
		userRoutes := v1.Group("/users")
		{
			userRoutes.GET("/", controllers.GetUsers)
			userRoutes.POST("/", controllers.PostUsers)
			userRoutes.PUT("/:id", controllers.UpdateUser)
			userRoutes.DELETE("/:id", controllers.DeleteUser)
		}
	}

	return r
}
