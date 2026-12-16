package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/infra"
	"github.com/munier-tech/capstone-project/repo"
	"github.com/munier-tech/capstone-project/service"
)

type ClassHandler struct {
	service service.ClassService
}

func RegisterClassHandler() ClassHandler {
	repo := repo.RegisterClassRepo(infra.DB)
	service := service.RegisterClassService(repo)
	return ClassHandler{
		service: service,
	}
}

func (h ClassHandler) CreateClassHandler(c *gin.Context) {
	var body dtos.RegisterClassDto

	if err := c.ShouldBindJSON(&body); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "invalid class data",
			"error":     err.Error(),
		})
		return
	}

	userIDValue, exists := c.Get("id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"error":     "unauthorized",
		})
		return
	}

	userID, ok := userIDValue.(int)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"error":     "invalid user ID",
		})
		return
	}

	registeredClass, statusCode, err := h.service.RegisterClass(body, userID)

	if err != nil {
		c.JSON(statusCode, gin.H{
			"isSuccess": false,
			"error":     err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"isSuccess": true,
		"message":   "class created successfully",
		"class":     registeredClass,
	})

}

func (h ClassHandler) GetAllClassesHandler(c *gin.Context) {
	classes, statusCode, err := h.service.GetAll()

	if err != nil {
		c.JSON(statusCode, gin.H{
			"isSuccess": false,
			"message":   err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"isSuccess": true,
		"message":   "classes fetched successfully",
		"classes":   classes,
	})

}

func (h ClassHandler) GetClassHandler(c *gin.Context) {

	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "invalid user id",
		})
		return
	}

	class, statusCode, err := h.service.GetOne(id)

	if err != nil {
		c.JSON(statusCode, gin.H{
			"isSuccess": false,
			"message":   err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"isSuccess": true,
		"message":   "class fetched successfully",
		"class":     class,
	})

}

func (h ClassHandler) UpdateClassHandler(c *gin.Context) {
	idStr := c.Param("id")
	var body dtos.UpdateClassDto

	id, err := strconv.Atoi(idStr)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "invalid class id",
		})
		return
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "invalid class data",
		})
		return
	}

	value, exists := c.Get("id")

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"message":   "User ID not found in authentication context",
		})
		return
	}

	userID, ok := value.(uint)
	if !ok || userID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"message":   "Invalid authenticated user ID",
		})
		return
	}

	class, statusCode, err := h.service.Update(id, body, userID)

	if err != nil {
		c.JSON(statusCode, gin.H{
			"isSuccess": false,
			"massage":   err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"isSuccess": true,
		"message":   "class updated successfully",
		"user":      class,
	})

}
