package service

import (
	"errors"
	"net/http"

	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/models"
	"github.com/munier-tech/capstone-project/repo"
)

type ClassService struct {
	repo repo.ClassRepo
}


func RegisterClassService(repo repo.ClassRepo) ClassService {
	return ClassService{
		repo:  repo,
	}
}


func(svc ClassService) RegisterClass(data dtos.RegisterClassDto , userId int) (*models.Class , int , error ) {

	var Teachers []models.Teachers 

	if len(data.TeacherId) > 0 {
		if err := svc.repo.DB.Where("id IN ?" ,data.TeacherId).Find(&Teachers).Error; err != nil {
			return nil , http.StatusInternalServerError ,  err
		}

		if len(Teachers) != len(data.TeacherId)  {
			return nil , http.StatusInternalServerError , errors.New("one or more teacher IDs do not exist")
		}
	}

	NewClass := models.Class{
		ClassName: data.ClassName,
		ClassCode: data.ClassCode,
		AcademicYear: data.AcademicYear,
		Section: data.Section,
		Shift: data.Shift,
		Teacher: Teachers,
		CreatedById: uint(userId),
	}

	RegisteredClass , err := svc.repo.RegisterClassRepo(NewClass)

	if err != nil {
		return nil , http.StatusInternalServerError , err
	}


	return RegisteredClass , http.StatusCreated , nil
}