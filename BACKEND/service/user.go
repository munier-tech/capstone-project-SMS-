package service

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/munier-tech/capstone-project/constants"
	"github.com/munier-tech/capstone-project/dtos"
	"github.com/munier-tech/capstone-project/helpers"
	"github.com/munier-tech/capstone-project/infra"
	"github.com/munier-tech/capstone-project/models"
	"github.com/munier-tech/capstone-project/repo"
	"gorm.io/gorm"
)

type UserService struct {
	repo repo.UserRepo
}

func RegisterUserService(repo repo.UserRepo) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (svc UserService) CreateUser(data dtos.CreateUserDto) (*models.User, int, error) {
	email := strings.ToLower(data.Email)
	if len(data.Password) < 8 {
		return nil, http.StatusBadRequest,
			errors.New("password must be at least 8 characters long")
	}

	slog.Info("Checking if email exists")
	_, err := svc.repo.GetUserEmail(email)

	if err == nil {
		slog.Error("user already exist")
		return nil, http.StatusConflict, errors.New("user already exist")
	}

	slog.Info("hashing password")

	hashedPassword, err := helpers.HashPassword(data.Password)
	if err != nil {
		slog.Error("Failed to generate hashed password")
		return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}

	slog.Info("Creating user now..")

	newUser, err := svc.repo.CreateUserRepo(models.User{
		Fullname: data.Fullname,
		Username: data.Username,
		Email:    email,
		Role :  data.Role,
		Password: hashedPassword,
	})

	if err != nil {
		slog.Error("unable to create user")
		return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}

	slog.Info("User created successfully")
	return newUser, http.StatusCreated, nil

}

func (svc UserService) GetAllUsers() (*[]models.User, int, error) {
	slog.Info("fetching all users..")
	users, err := svc.repo.GetAllUsersRepo()
	  if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, http.StatusNotFound, errors.New(constants.NotFoundError)
        }

        return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
    }

	return users, http.StatusOK, nil
}

func (svc UserService) GetOneUser(id int) (*models.User, int, error) {
	user, err := svc.repo.GetOneUserRepo(id)
	  if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, http.StatusNotFound, errors.New(constants.NotFoundError)
        }

        return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
    }

	return user, http.StatusOK, nil
}

func (svc UserService) UpdateUser(id int, data dtos.UpdateUserDto) (*models.User, int, error) {

	updatedUser, err := svc.repo.GetOneUserRepo(id)

	if err != nil {
		return nil, http.StatusInternalServerError,
			errors.New(constants.InternalServerError)
	}

	if updatedUser == nil {
		return nil, http.StatusNotFound,
			errors.New("user not found")
	}

	email := strings.ToLower(strings.TrimSpace(data.Email))

	updatedUser.Username = data.Username
	updatedUser.Email = email
	updatedUser.Fullname = data.Fullname

	// Only update password if a new password is provided
	if data.Password != "" {

		if len(data.Password) < 8 {
			return nil, http.StatusBadRequest,
				errors.New("password must be at least 8 characters long")
		}

		slog.Info("hashing password...")

		hashedPassword, err := helpers.HashPassword(data.Password)

		if err != nil {
			return nil, http.StatusInternalServerError,
				errors.New(constants.InternalServerError)
		}

		updatedUser.Password = hashedPassword
	}

	user, err := svc.repo.UpdateUserRepo(*updatedUser)

	if err != nil {
		return nil, http.StatusInternalServerError,
			errors.New(constants.InternalServerError)
	}

	return user, http.StatusOK, nil
}
func (svc UserService) DeleteUser(id int) (int, error) {

	DeleteUser, err := svc.repo.GetOneUserRepo(id)

	if DeleteUser == nil {
		return http.StatusBadRequest,
			errors.New("User not found")
	}

	if err != nil {
		return http.StatusInternalServerError,
			errors.New(constants.DeleteInternalServerError)
	}

	err = svc.repo.DeleteUserRepo(*DeleteUser)

	if err != nil {
		return http.StatusInternalServerError,
			errors.New(constants.DeleteInternalServerError)
	}

	return http.StatusOK, nil
}

func (svc UserService) Login(request dtos.LoginRequest) (response *dtos.LoginResponse, statusCode int, err error) {
	email := strings.ToLower(request.Email)

	user, err := svc.repo.GetUserEmail(email)
	if err != nil {
		slog.Error("user email not found")
		response = nil
		statusCode = http.StatusUnauthorized
		err = errors.New(constants.CredentialsError)

		return
	}

	err = helpers.ComparePassword(user.Password, request.Password)

	if err != nil {
		response = nil
		statusCode = http.StatusUnauthorized
		err = errors.New(constants.CredentialsError)

		return
	}

	accessTokenExpTime := time.Now().Add(time.Minute * 15).Unix()
	refreshTokenExpTime := time.Now().Add(time.Hour * 24 * 3).Unix()
	AccessSecret := infra.Configurations.Access_token
	refreshSecret := infra.Configurations.Refresh_token

	accessToken, err := helpers.GenerateTokens(int(user.ID), user.Email, AccessSecret, accessTokenExpTime , user.Role)
	if err != nil {
		response = nil
		statusCode = http.StatusInternalServerError
		err = errors.New(constants.InternalServerError)
		return
	}
	refreshToken, err := helpers.GenerateTokens(int(user.ID), user.Email, refreshSecret, refreshTokenExpTime , user.Role)

	if err != nil {
		response = nil
		statusCode = http.StatusInternalServerError
		err = errors.New(constants.InternalServerError)
		return
	}

	response = &dtos.LoginResponse{
		User:         *user,
		AccessToken:  *accessToken,
		RefreshToken: *refreshToken,
	}
	statusCode = http.StatusOK
	err = nil

	err = svc.repo.UpdateLastLoginIn(int(user.ID))

	if err != nil {
		response = nil
		statusCode = http.StatusInternalServerError
		err = errors.New(constants.InternalServerError)
		return
	}

	return
}

func (svc UserService) WhoAmI(id int) (*models.User, error) {

	user, err := svc.repo.GetOneUserRepo(id)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (svc UserService) RefreshToken(email string) (*dtos.LoginResponse, int, error) {
	user, err := svc.repo.GetUserEmail(email)

	slog.Info("Fetching user email for refresh token..")
	if err != nil {
		slog.Error("failed to get user email",
			"email", email,
			"error", err)
		return nil, http.StatusUnauthorized,
			errors.New("unauthorized failed to get user email")
	}

	configAccess := infra.Configurations.Access_token
	configRefresh := infra.Configurations.Refresh_token
	accessExpDate := time.Now().Add(time.Minute * 15).Unix()
	refreshExpDate := time.Now().Add(time.Hour * 24 * 3).Unix()

	accessToken, err := helpers.GenerateTokens(int(user.ID), user.Email, configAccess, accessExpDate , user.Role)

	if err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}

	refreshToken, err := helpers.GenerateTokens(int(user.ID), user.Email, configRefresh, refreshExpDate , user.Role)

	if err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}

	err = svc.repo.UpdateLastLoginIn(int(user.ID))

	if err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.InternalServerError)
	}

	return &dtos.LoginResponse{
		User:         *user,
		AccessToken:  *accessToken,
		RefreshToken: *refreshToken,
	}, http.StatusOK, nil
}
