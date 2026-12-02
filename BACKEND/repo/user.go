package repo

import (
	"github.com/munier-tech/capstone-project/models"
	"gorm.io/gorm"
)

type UserRepo struct {
	DB *gorm.DB
}


func RegisterUserRepo(db *gorm.DB) UserRepo {
	return UserRepo{
		DB : db,
	}
}


func(repo UserRepo) CreateUserRepo(data models.User) (*models.User , error) {
	 if err :=  repo.DB.Create(&data).Error; err != nil {
		return nil , err
	 }

	 return &data , nil
}


func(repo UserRepo) GetUserEmail(email string) (*models.User , error) {
	var user models.User
    err := repo.DB.Where("email = ?" , email).First(&user).Error

	if err != nil {
		return nil , err
	}

	return &user , nil
}