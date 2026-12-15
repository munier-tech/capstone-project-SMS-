package handlers

import (
	"log/slog"
	"net/http"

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

	registeredClass, statusCode, err := h.service.RegisterClass(body , userID)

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
