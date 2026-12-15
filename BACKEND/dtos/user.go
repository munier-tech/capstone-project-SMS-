package dtos

import "github.com/munier-tech/capstone-project/models"

type CreateUserDto struct {
	Fullname string      `json:"fullname" binding:"required"`
	Username string      `json:"username" binding:"required"`
	Email    string      `json:"email" binding:"required,email"`
	Role     models.Role `json:"role" binding:"required,oneof=ADMIN CASHIER STUDENT STUDENT_AFFAIRS"`
	Password string      `json:"password" binding:"required,min=8,max=128"`
}

type UpdateUserDto struct {
	Fullname string `json:"fullname" binding:"required"`
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	User         models.User `json:"user"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
}
