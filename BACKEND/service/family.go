package service

import (
	"errors"
	"net/http"

	"github.com/munier-tech/capstone-project/constants"
	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/models"
	"github.com/munier-tech/capstone-project/repo"
)

type FamilyService struct {
	repositery repo.FamilyRepo
}

func NewFamilyService(repositery repo.FamilyRepo) *FamilyService {
	return &FamilyService{
		repositery: repositery,
	}
}

func (svc FamilyService) CreateFamily(data dtos.CreateFamilyReq) (int, error) {

	CreateFamily := models.Family{
		FamilyName:   data.FamilyName,
		FatherName:   data.FatherName,
		MotherName:   data.MotherName,
		FatherNumber: data.FatherNumber,
		MotherNumber: data.MotherNumber,
		Address:      data.Address,
	}

	if data.FamilyName == "" {
		return http.StatusBadRequest, errors.New(constants.CredentialsError)
	}

	if err := svc.repositery.CreateFamily(CreateFamily); err != nil {
		return http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}

	return http.StatusCreated, nil
}
