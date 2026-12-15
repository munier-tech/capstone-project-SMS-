package service

import (
	"net/http"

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

	NewTeacher := models.Teachers{
		Name:        data.Name,
		PhoneNumber: data.PhoneNumber,
	}

	RegisterTeacher, err := svc.repo.RegisterTeacherRepo(NewTeacher)

	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	return RegisterTeacher, http.StatusCreated, nil
}
