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

type FamilyHandler struct {
	service service.FamilyService
}

func NewFamilyHandler() FamilyHandler {
	repo := repo.NewFamilyRepo(infra.DB)
	service := service.NewFamilyService(*repo)
	return FamilyHandler{
		service: *service,
	}
}

func (h FamilyHandler) CreateFamily(c *gin.Context) {
	var body dtos.CreateFamilyReq

	if err := c.ShouldBindJSON(&body); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "invalid family data",
			"error":     err.Error(),
		})
		return
	}

	

	 statusCode, err := h.service.CreateFamily(body)

	if err != nil {
		c.JSON(statusCode, gin.H{
			"isSuccess": false,
			"error":     err.Error(),
		})
		return
	}

	c.JSON(statusCode, gin.H{
		"isSuccess": true,
		"message":   "family created successfully",
	})

}