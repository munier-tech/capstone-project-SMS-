package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/constants"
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
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid user data",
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
		 c.JSON(statusCode, gin.H{
			"message" : errors.New(constants.InternalServerError),
		}) 
	}

	c.JSON(statusCode , gin.H{
		"isSuccess" : true,
		"message" : "user fetched succefully",
		"user" : user,
	})
}



func (handler UserHandler) UpdateUserHandler(c *gin.Context) {
	idStr := c.Param("id")
	var body dtos.UpdateUserDto

	id , err := strconv.Atoi(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest , gin.H{
			"isSuccess" : false,
			"message" : "invalid user id",
		})
		return 
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSucess" : false,
			"message" : "invalid user data",
		})
		return
	}

	user , statusCode , err := handler.userService.UpdateUser(id , body)

	if err != nil {
		c.JSON(statusCode , gin.H{
			"isSuccess" : false,
			"massage" : err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"isSuccess" : true,
		"message" : "user updated successfully",
		"user" : user,
	})
}



func (handler UserHandler) Login(c *gin.Context) {
	var request dtos.LoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest , gin.H{
			"is_success" : false,
			"error" : err.Error(), 
		})
		return
	}
	response , statusCode , err := handler.userService.Login(request)

	if err != nil {
		c.JSON(statusCode , gin.H{
			"is_success" : false,
			"message" : "failed to login",
			"error" : err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK , gin.H{
		"is_success" : true,
		"Login" : response,
	})
}