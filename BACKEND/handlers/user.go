package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/constants"
	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/infra"
	"github.com/munier-tech/capstone-project/repo"
	"github.com/munier-tech/capstone-project/service"
)


type UserHandler struct {
	userService *service.UserService
}



func RegisterUserHandler() *UserHandler {
	repo := repo.RegisterUserRepo(infra.DB)
	userSvc := service.RegisterUserService(repo)
	return &UserHandler{
		userService: userSvc,
	}
}

func (h UserHandler) CreateUserHandler(c *gin.Context) {
	var body dtos.CreateUserDto

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid user data",
			"error":   err.Error(),
		})
		return
	}

	user, statusCode, err := h.userService.CreateUser(body)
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

func (h UserHandler) GetAllUsersHandler(c *gin.Context) {
	users, statusCode, err := h.userService.GetAllUsers()

	if err != nil {
		c.JSON(statusCode, gin.H{
			"message": "failed to fetch users",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"message": "users fetched successfully",
		"users":   users,
	})
}

func (h UserHandler) GetOneUserHandler(c *gin.Context) {
	idstr := c.Param("id")

	id, err := strconv.Atoi(idstr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"error":     errors.New("invalid user id"),
		})
		return
	}

	user, statusCode, err := h.userService.GetOneUser(id)
	if err != nil {
		c.JSON(statusCode, gin.H{
			"message": errors.New(constants.InternalServerError),
		})
	}

	c.JSON(statusCode, gin.H{
		"isSuccess": true,
		"message":   "user fetched succefully",
		"user":      user,
	})
}

func (h UserHandler) UpdateUserHandler(c *gin.Context) {
	idStr := c.Param("id")
	var body dtos.UpdateUserDto

	id, err := strconv.Atoi(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "invalid user id",
		})
		return
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSucess": false,
			"message":  "invalid user data",
		})
		return
	}

	user, statusCode, err := h.userService.UpdateUser(id, body)

	if err != nil {
		c.JSON(statusCode, gin.H{
			"isSuccess": false,
			"massage":   err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"isSuccess": true,
		"message":   "user updated successfully",
		"user":      user,
	})
}


func (h UserHandler) DeleteUserHandler(c *gin.Context) {
	idStr := c.Param("id")


	 id , err := strconv.Atoi(idStr)

	 if err != nil {
		c.JSON(http.StatusBadRequest , gin.H{
			"isSuccess" : false,
			"message" : "invalid user id",
		})
		return
	 }

	 statusCode , err := h.userService.DeleteUser(id)

	 if err != nil {
		c.JSON(statusCode , gin.H{
			"isSuccess" : false,
			"message" : err.Error(),
		})
		return
	 }

	 c.JSON(statusCode, gin.H{
		"isSuccess" : true,
		"Data" : "user deleted successfully",
	 })
}

func (h UserHandler) Login(c *gin.Context) {
	var request dtos.LoginRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"is_success": false,
			"error":      err.Error(),
		})
		return
	}
	response, statusCode, err := h.userService.Login(request)

	if err != nil {
		c.JSON(statusCode, gin.H{
			"is_success": false,
			"message":    "failed to login",
			"error":      err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"is_success": true,
		"Login":      response,
	})
}

func (h UserHandler) WhoAmIHandler(c *gin.Context) {

	userID, exists := c.Get("id")
	userEmail := c.MustGet("email")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"message":   "User not authenticated",
		})
		return
	}

	fmt.Println("USER ID INFO")
	fmt.Println("------------------")
	fmt.Printf("USER ID EXISTS: %v\n", exists)
	fmt.Printf("USER ID VALUE: %v\n", userID)
	fmt.Printf("USER ID TYPE: %T\n", userID)
	
	fmt.Println("USER EMAIL INFO")
	fmt.Println("------------------")
	fmt.Printf("USER EMAIL TYPE: %T\n", userEmail)
	fmt.Printf("USER EMAIL VALUE: %v\n", userEmail)

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "User ID not found",
		})
		return
	}

	id, ok := userID.(int)

	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"message":   "Invalid user ID",
		})
		return
	}

	user, err := h.userService.WhoAmI(id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"error":     err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"isSuccess": true,
		"user":      user,
	})
}


func (h UserHandler) RefreshTokenHandler(c *gin.Context) {
	email := c.GetString("email")

	  if email == "" {
        c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
            "isSuccess": false,
            "error":     "Email not found in authentication context",
        })
        return
    }
	
	response , statusCode , err := h.userService.RefreshToken(email)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess" : false,
			"error" : err.Error(),
		})
		return
	}

	c.JSON(statusCode , gin.H{
		"isSuccess" : true,
		"message" : "refreshToken generated successfully",
		"response" : response,
	})
}