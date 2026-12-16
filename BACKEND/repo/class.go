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

func (repo ClassRepo) GetClasses() ([]models.Class, error) {
	var classes []models.Class

	if err := repo.DB.
		Preload("Teacher").
		Preload("CreatedBy").
		Preload("UpdatedBy").
		Find(&classes).Error; err != nil {
		return nil, err
	}

	return classes, nil
}

func (repo ClassRepo) GetOne(id int) (*models.Class, error) {
	var class models.Class
	if err := repo.DB.
		Where("id = ?", id).
		Preload("Teacher").
		Preload("CreatedBy").
		Preload("UpdatedBy").First(&class).Error; err != nil {
		return nil, err
	}
	return &class, nil
}


func (repo ClassRepo) Update(data models.Class) (*models.Class, error) {
    if err := repo.DB.Save(&data).Error; err != nil {
        return nil, err
    }


    if err := repo.DB.
        Preload("Teacher").
        Preload("CreatedBy").
        Preload("UpdatedBy").
        First(&data, data.ID).Error; err != nil {
        return nil, err
    }

    return &data, nil
}