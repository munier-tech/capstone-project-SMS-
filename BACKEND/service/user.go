package service

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/munier-tech/capstone-project/constants"
	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/helpers"
	"github.com/munier-tech/capstone-project/models"
	"github.com/munier-tech/capstone-project/repo"
)

type UserService struct {
	repo repo.UserRepo
}

func RegisterUserService(repo repo.UserRepo) *UserService {
	return &UserService{
		repo : repo,
	}
}

func (svc UserService) CreateUser(data dtos.CreateUserDto) ( *models.User , int , error ) {
	email := strings.ToLower(data.Email)

	slog.Info("Checking if email is exist")
	_, err := svc.repo.GetUserEmail(email); 

	if err == nil {
		slog.Error("user already exist")
		return nil, http.StatusConflict , errors.New("user already exist")
	}

	slog.Info("hashing password")

	hashedPassword , err := helpers.HashPassword(data.Password)
	if err != nil {
		slog.Error("Failed to generate hashed password")
		return nil , http.StatusInternalServerError , errors.New(constants.InternalServerError)
	}

	


	slog.Info("Creating user now..")

	newUser , err := svc.repo.CreateUserRepo(models.User{
		Fullname: data.Fullname,
		Username: data.Username,
		Email: email,
		Password: hashedPassword,
	})

	if err != nil {
	slog.Error("unable to create user")
	return nil , http.StatusInternalServerError , errors.New(constants.InternalServerError)
	}


	slog.Info("User created successfully")
	return newUser , http.StatusCreated , nil

}


func(svc UserService) GetAllUsers() (*[]models.User , int , error) {
	slog.Info("fetching all users..")
	users , err :=  svc.repo.GetAllUsersRepo();
	if err != nil {
	return nil , http.StatusInternalServerError , errors.New(constants.InternalServerError)
	}

	return users , http.StatusOK , nil
}

func (svc UserService) GetOneUser(id int) (*models.User , int ,  error ) {
	user , err := svc.repo.GetOneUserRepo(id)
	if err != nil {
		return nil , http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}

	return user , http.StatusOK , nil
}



// func (svc UserService) UpdateUser(id int) (*dtos.UpdateUserDto , int , error) {
// 	updatedUser , err := svc.repo.get(id)

// 	updatedUser := 
	
	
// }