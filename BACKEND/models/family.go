package models

type Family struct {
	ID           int    `json:"id"`
	FamilyName   string `json:"familyName"`
	FatherName   string `json:"fatherName"`
	MotherName   string `json:"motherName"`
	FatherNumber string `json:"fatherNumber"`
	MotherNumber string `json:"motherNumber"`
	Address      string `json:"address"`
	CreatedById  uint   `json:"createdById" gorm:"not null"`
	UpdatedById  uint   `json:"updatedById"`
	CreatedBy    User   `json:"createdBy" gorm:"foreignKey:CreatedById"`
	UpdatedBy    User   `json:"updatedBy" gorm:"foreignKey:UpdatedById"`
}
