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
	TeacherHandler := handlers.RegisterTeacherHandler()
	FamilyHandler := handlers.NewFamilyHandler()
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
		ClassGroup.POST("/register" , middlewares.Auth(), middlewares.RequiredRole("ADMIN STUDENT_AFFAIRS") , ClassHandler.CreateClassHandler)
		ClassGroup.GET("/" , middlewares.Auth(), middlewares.RequiredRole("ADMIN STUDENT_AFFAIRS") , ClassHandler.GetAllClassesHandler)
		ClassGroup.GET("/:id" , middlewares.Auth(), middlewares.RequiredRole("ADMIN") , ClassHandler.GetClassHandler)
		ClassGroup.PUT("/:id" , middlewares.Auth(), middlewares.RequiredRole("ADMIN") , ClassHandler.UpdateClassHandler)
	}


	// TEACHER GROUP

	TeachersGroup := apiGroup.Group("/teachers")
	{
		TeachersGroup.POST("/register" , middlewares.Auth(), middlewares.RequiredRole("ADMIN") , TeacherHandler.CreateTeacherHandler )
	}

	// FAMILY GROUP

	FamilyGroup := apiGroup.Group("/family")
	{
		FamilyGroup.POST("/register" , middlewares.Auth(), middlewares.RequiredRole("ADMIN , CASHIER") , FamilyHandler.CreateFamily)
	}

}
