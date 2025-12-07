package main

import (
	"github.com/gin-gonic/gin"
	v1handler "github.com/user-manager-gin-framework/internal/api/v1"
)

func main() {
	r := gin.Default()
	v1 := r.Group("/api/v1")
	{
		user := v1.Group("/users")
		{
			userHandler := v1handler.NewUserHandler()
			// Get list user
			user.GET("/", userHandler.GetUsers)

			// Get user
			user.GET("/:uuid", userHandler.GetUser)

			// Thêm user
			user.POST("/", userHandler.NewUser)
			// Thêm user
			user.PUT("/:uuid", userHandler.UpdateUser)

			// Thêm user
			user.DELETE("/:uuid", userHandler.DeleteUser)
		}
	}
	r.Run()
}
