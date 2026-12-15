package repo

import (
	"errors"
	"time"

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


func (repo UserRepo) GetAllUsersRepo() (*[]models.User , error ) {
	var users *[]models.User
	if err := repo.DB.Find(&users).Error; err != nil {
		return nil , errors.New("failed to get users")
	}
	return users , nil
}

func (repo UserRepo) GetOneUserRepo(id int)   (*models.User , error ) {
	var user *models.User
	if err := repo.DB.Where("id = ?" , id).First(&user).Error; err != nil {
		return nil , err
	}
	return user , nil 
}

func (repo UserRepo) UpdateUserRepo(user models.User) (*models.User , error ) {
	if err := repo.DB.Save(&user).Error; err != nil {
		return nil , err
	}
	return &user , nil 
}

func (repo UserRepo) DeleteUserRepo(user models.User) ( error ) {
	if err := repo.DB.Delete(&user).Error; err != nil {
		return err
	}
	return  nil 
}



func (repo UserRepo) UpdateLastLoginIn(userId int) error {
	err := repo.DB.Model(&models.User{}).Where("id = ?" , userId).Update("lastLogin" ,time.Now()).Error 
	if err != nil {
		return err
	}
	return nil
} 