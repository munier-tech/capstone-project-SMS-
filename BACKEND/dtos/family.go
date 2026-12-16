package dtos


type CreateFamilyReq struct {
	FamilyName   string `json:"familyName" binding:"required"`
	FatherName   string `json:"fatherName" binding:"required"`
	MotherName   string `json:"motherName" binding:"required"`
	FatherNumber string `json:"fatherNumber" binding:"required"`
	MotherNumber string `json:"motherNumber" binding:"required"`
	Address      string `json:"address" binding:"required"`
}