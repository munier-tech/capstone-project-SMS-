package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/handlers"

)

func RegisterRoutes(r *gin.Engine) {
	userHandler := handlers.RegisterUserHandler() 
	apiGroup := r.Group("/api")
	UserGroup := apiGroup.Group("/users")

	UserGroup.POST("create" , userHandler.CreateUserHandler)
	UserGroup.GET("" , userHandler.GetAllUsersHandler)
}