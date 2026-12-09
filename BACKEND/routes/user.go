package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/handlers"
	"github.com/munier-tech/capstone-project/middlewares"
)

func RegisterRoutes(r *gin.Engine) {
	userHandler := handlers.RegisterUserHandler() 
	apiGroup := r.Group("/api")
	UserGroup := apiGroup.Group("/users")

	UserGroup.POST("create" , userHandler.CreateUserHandler)
	UserGroup.GET("" , middlewares.Auth() , userHandler.GetAllUsersHandler)
	UserGroup.GET("/:id" , userHandler.GetOneUserHandler)
	UserGroup.PUT("/:id" , userHandler.UpdateUserHandler)
	UserGroup.POST("/login" , userHandler.Login)
}