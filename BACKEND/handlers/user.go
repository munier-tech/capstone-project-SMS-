package handlers

import (
	"errors"
	"net/http"
	"strconv"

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


func(handler UserHandler) GetAllUsersHandler(c *gin.Context) {
	users , statusCode , err := handler.userService.GetAllUsers()

	if err != nil {
		c.JSON(statusCode, gin.H{
			"message" : "failed to fetch users",
			"error" : err.Error(),
		})
		return 
	}

	c.JSON(statusCode , gin.H{
		"message" : "users fetched successfully",
		"users" : users,
	})
}


func (handler UserHandler) GetOneUserHandler(c *gin.Context) {
	idstr := c.Param("id")

	id , err := strconv.Atoi(idstr)
	if err != nil {
		c.JSON(http.StatusInternalServerError , gin.H{
			"isSuccess" : false,
			"error" : errors.New("invalid user id"),
		})
		return
	}

	user , statusCode , err := handler.userService.GetOneUser(id)
	if err != nil {
		return nil , statusCode , 
	}
}