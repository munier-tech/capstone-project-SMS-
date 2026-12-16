package service

import (
	"errors"
	"net/http"

	"github.com/munier-tech/capstone-project/constants"
	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/models"
	"github.com/munier-tech/capstone-project/repo"
	"gorm.io/gorm"
)

type ClassService struct {
	repo repo.ClassRepo
}

func RegisterClassService(repo repo.ClassRepo) ClassService {
	return ClassService{
		repo: repo,
	}
}

func (svc ClassService) RegisterClass(data dtos.RegisterClassDto, userId int) (*models.Class, int, error) {

	var Teachers []models.Teachers

	if len(data.TeacherId) > 0 {
		if err := svc.repo.DB.Where("id IN ?", data.TeacherId).Find(&Teachers).Error; err != nil {
			return nil, http.StatusInternalServerError, err
		}

		if len(Teachers) != len(data.TeacherId) {
			return nil, http.StatusInternalServerError, errors.New("one or more teacher IDs do not exist")
		}
	}

	NewClass := models.Class{
		ClassName:    data.ClassName,
		ClassCode:    data.ClassCode,
		AcademicYear: data.AcademicYear,
		Section:      data.Section,
		Shift:        data.Shift,
		Teacher:      Teachers,
		CreatedById:  uint(userId),
	}

	RegisteredClass, err := svc.repo.RegisterClassRepo(NewClass)

	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	return RegisteredClass, http.StatusCreated, nil
}

func (svc ClassService) GetAll() ([]models.Class, int, error) {
	classes, err := svc.repo.GetClasses()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New(constants.NotFoundError)
		}

		return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}
	return classes, http.StatusOK, nil
}

func (svc ClassService) GetOne(id int) (*models.Class, int, error) {
	class, err := svc.repo.GetOne(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New(constants.NotFoundError)
		}

		return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}
	return class, http.StatusOK, nil
}

func (svc ClassService) Update(id int, data dtos.UpdateClassDto , userId uint) (*models.Class, int, error) {

	class, statusCode, err := svc.GetOne(id)
	if err != nil {
		return nil, statusCode, err
	}

	if class == nil {
		return nil, http.StatusNotFound, errors.New(constants.NotFoundError)
	}

	var teachers []models.Teachers

	if len(data.TeacherId) > 0 {
		if err := svc.repo.DB.Where("id IN ?", data.TeacherId).Find(&teachers).Error; err != nil {
			return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
		}

		if len(teachers) != len(data.TeacherId) {
			return nil, http.StatusBadRequest, errors.New("one or more teacher IDs do not exist")
		}
	}

	class.ClassName = data.ClassName
	class.ClassCode = data.ClassCode
	class.AcademicYear = data.AcademicYear
	class.Section = data.Section
	class.Shift = data.Shift
	class.Teacher = teachers
	class.UpdatedById = &userId

	updatedClass, err := svc.repo.Update(*class)
	if err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}

	if err := svc.repo.DB.Model(updatedClass).
		Association("Teacher").
		Replace(teachers); err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}

	return updatedClass, http.StatusOK, nil
}
