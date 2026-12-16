package repo

import (
	"github.com/munier-tech/capstone-project/models"
	"gorm.io/gorm"
)

type FamilyRepo struct {
	DB *gorm.DB
}



func NewFamilyRepo(db *gorm.DB) *FamilyRepo{
 return &FamilyRepo{
	DB : db,
 }
}



func (repo FamilyRepo) CreateFamily(data models.Family) (error) {
	return repo.DB.Create(&data).Error
}