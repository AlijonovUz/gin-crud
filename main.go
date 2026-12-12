package main

import (
	"gin-crud/internal/handlers"
	"gin-crud/internal/store"

	"github.com/gin-gonic/gin"
)

func main() {
	userStore := store.NewUserStore()
	userHandler := handlers.NewUserHandler(userStore)

	router := gin.Default()

	v1 := router.Group("/api/v1")
	{
		users := v1.Group("/users")
		{
			users.GET("", userHandler.GetUsers)
			users.GET("/:id", userHandler.GetUserById)
			users.POST("", userHandler.CreateUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}

	_ = router.Run(":8080")
}
