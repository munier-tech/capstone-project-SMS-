package repo

import (
	"github.com/munier-tech/capstone-project/models"
	"gorm.io/gorm"
)

type ClassRepo struct {
	DB *gorm.DB
}

func RegisterClassRepo(db *gorm.DB) ClassRepo {
	return ClassRepo{
		DB: db,
	}
}

func (repo ClassRepo) RegisterClassRepo(data models.Class) (*models.Class, error) {
	if err := repo.DB.Create(&data).Error; err != nil {
		return nil, err
	}

	  if err := repo.DB.
        Preload("CreatedBy").
        Preload("UpdatedBy").
        Preload("Teacher").
        First(&data, data.ID).Error; err != nil {
        return nil, err
    }

	return &data, nil
}
