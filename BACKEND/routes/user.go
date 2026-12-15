package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/handlers"
	"github.com/munier-tech/capstone-project/middlewares"
)

func RegisterRoutes(r *gin.Engine) {
	// REGISTERE HANDLERS
	userHandler := handlers.RegisterUserHandler()
	ClassHandler := handlers.RegisterClassHandler()
	// USER GROUPS
	apiGroup := r.Group("/api")
	UserGroup := apiGroup.Group("/users")
	// USER API
	{
		UserGroup.POST("create", middlewares.Auth(), middlewares.RequiredRole("ADMIN"), userHandler.CreateUserHandler)
		// READ API
		UserGroup.GET("", middlewares.Auth(), userHandler.GetAllUsersHandler)
		UserGroup.GET("/:id", userHandler.GetOneUserHandler)
		// LOGIN API
		UserGroup.GET("/whoami", middlewares.Auth(), userHandler.WhoAmIHandler)
		UserGroup.POST("/login", userHandler.Login)
		// UPDATE API
		UserGroup.PUT("/:id", userHandler.UpdateUserHandler)
		// DELETE API
		UserGroup.DELETE("/:id", userHandler.DeleteUserHandler)
		// REFRESHTOKEN API
		UserGroup.POST("/refresh-token", middlewares.RefreshTokenAuth(), userHandler.RefreshTokenHandler)
	}

	// CLASS GROUP

	ClassGroup := apiGroup.Group("/classes")
	{
		ClassGroup.POST("/register" , middlewares.Auth(), ClassHandler.CreateClassHandler)
	}

}
