package dtos

import "github.com/munier-tech/capstone-project/models"

type CreateUserDto struct {
	Fullname string `json:"fullname" biding:"required"`
	Username string `json:"username" biding:"required"`
	Email    string `json:"email" biding:"required,email"`
	Password string `json:"password" biding:"required, min=8,max=128"`
}

type UpdateUserDto struct {
	Fullname string `json:"fullname" biding:"required"`
	Username string `json:"username" biding:"required"`
	Email    string `json:"email" biding:"required,email"`
	Password string `json:"password" biding:"required, min=8,max=128"`
}

type LoginRequest struct {
	Email    string `json:"email" biding:"required,email"`
	Password string `json:"password" biding:"required, min=8,max=128"`
}

type LoginResponse struct {
	User         models.User `json:"user"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
}
