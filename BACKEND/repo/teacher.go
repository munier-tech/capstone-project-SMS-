package repo

import (
	"github.com/munier-tech/capstone-project/models"
	"gorm.io/gorm"
)

type TeacherRepo struct {
	DB *gorm.DB
}

func RegisterTeacherRepo(db *gorm.DB) TeacherRepo {
	return TeacherRepo{
		DB: db,
	}
}

func (repo TeacherRepo) RegisterTeacherRepo(data models.Teachers) (*models.Teachers, error) {
	if err := repo.DB.Create(&data).Error; err != nil {
		return nil, err
	}

	return &data, nil
}
