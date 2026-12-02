package infra

import (
	"fmt"

	"github.com/munier-tech/capstone-project/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dns := "host=localhost user=postgres password=123456 dbname=school_management_system port=5432 sslmode=disable"

	db , err := gorm.Open(postgres.Open(dns) , &gorm.Config{})

	if err != nil {
		panic("❌DATABASE CONNECTION FAILED")
	}

	fmt.Println("✅DATABASE CONNECTION SUCCESS")

	db.AutoMigrate(models.User{})

	DB = db
}