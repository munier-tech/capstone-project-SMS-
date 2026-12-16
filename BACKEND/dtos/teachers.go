package dtos

type Teachers struct {
	Name        string `json:"name" binding:"required"`
	PhoneNumber string `json:"phoneNumber" binding:"required"`
	ClassId     []uint `json:"class_id" binding:"required"`
}
