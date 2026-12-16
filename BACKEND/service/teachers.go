package service

import (
	"errors"
	"net/http"

	"github.com/munier-tech/capstone-project/constants"
	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/models"
	"github.com/munier-tech/capstone-project/repo"
)

type TeacherService struct {
	repo repo.TeacherRepo
}

func RegisterTeacherService(repo repo.TeacherRepo) TeacherService {
	return TeacherService{
		repo: repo,
	}
}

func (svc TeacherService) CreateTeacher(data dtos.Teachers) (*models.Teachers, int, error) {

	var Classes []models.Class

	if len(data.ClassId) > 0 {
		if err := svc.repo.DB.Where("id IN ?", data.ClassId).Find(&Classes).Error; err != nil {
			return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
		}
	}

	if len(Classes) != len(data.ClassId) {
		return nil, http.StatusInternalServerError, errors.New("one or more class IDs do not exist")

	}

	NewTeacher := models.Teachers{
		Name:        data.Name,
		PhoneNumber: data.PhoneNumber,
		Class:       Classes,
	}

	RegisterTeacher, err := svc.repo.RegisterTeacherRepo(NewTeacher)

	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	return RegisterTeacher, http.StatusCreated, nil
}
