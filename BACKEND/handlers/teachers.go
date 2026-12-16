package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/infra"
	"github.com/munier-tech/capstone-project/repo"
	"github.com/munier-tech/capstone-project/service"
)

type TeacherHandler struct {
	service service.TeacherService
}


func RegisterTeacherHandler() TeacherHandler{
	repo := repo.RegisterTeacherRepo(infra.DB)
	svc := service.RegisterTeacherService(repo)
	return TeacherHandler{
		service: svc,
	}
}


func (h TeacherHandler) CreateTeacherHandler(c *gin.Context) {
	var body dtos.Teachers


	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest , gin.H{
			"isSuccess" : false,
			"message" : "invalid teacher body",
		})
		return
	}



	registeredTeacher , statusCode , err := h.service.CreateTeacher(body)

	if err != nil {
		c.JSON(statusCode , gin.H{
			"isSuccess" : false,
			"message" : err.Error(),
		})
		return
	}


	c.JSON(statusCode , gin.H{
			"isSuccess" : true,
			"message" : "teacher created successfully",
			"teacher" : registeredTeacher,
		})
}