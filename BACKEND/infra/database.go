package infra

import (
	"fmt"
	"log"

	"github.com/munier-tech/capstone-project/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {

	dns := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable" , Configurations.DB_host , Configurations.DB_user , Configurations.DB_password , Configurations.DB_name , Configurations.DB_port)

	db , err := gorm.Open(postgres.Open(dns) , &gorm.Config{})

	if err != nil {
		log.Fatalf("❌ DATABASE CONNECTION FAILED: %v", err)
	}

	fmt.Println("✅DATABASE CONNECTION SUCCESS")

    err = db.AutoMigrate(
        &models.User{},
        &models.Teachers{},
        &models.Class{},
    )

    if err != nil {
        log.Fatalf("DATABASE MIGRATION FAILED: %v", err)
    }


	DB = db
}