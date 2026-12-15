package dtos

type Teachers struct{
	Name string `json:"name" binding:"required"`
	PhoneNumber string `json:"phoneNumber" binding:"required"`
}