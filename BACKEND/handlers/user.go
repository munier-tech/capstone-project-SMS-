package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/infra"
	"github.com/munier-tech/capstone-project/repo"
	"github.com/munier-tech/capstone-project/service"
)

// import "github.com/munier-tech/capstone-project/service"

type UserHandler struct {
	userService *service.UserService
}

// func RegisterUserHandler(userSerice service.UserService) *UserHandler {
// 	return &UserHandler{
// 		userService: userSerice,
// 	}
// }

func RegisterUserHandler() *UserHandler {
	repo := repo.RegisterUserRepo(infra.DB)
	userSvc := service.RegisterUserService(repo)
	return &UserHandler{
		userService: userSvc,
	}
}



func (handler UserHandler) CreateUserHandler(c *gin.Context) {
	var body dtos.CreateUserDto

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "failed to create user info",
			"error":   err.Error(),
		})
		return
	}

	user, statusCode, err := handler.userService.CreateUser(body)
	if err != nil {
		c.JSON(statusCode, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"message": "User Created Successfully",
		"user":    user,
	})

}
