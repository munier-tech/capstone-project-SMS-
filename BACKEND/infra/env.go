package infra

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/munier-tech/capstone-project/conf"
)



var Configurations conf.AppConfig

func InitEnv() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("❌Failed to connect env variables")
	}

	Configurations.Port = os.Getenv("PORT")
	Configurations.DB_host = os.Getenv("DB_HOST")
	Configurations.DB_name = os.Getenv("DB_NAME")
	Configurations.DB_password = os.Getenv("DB_PASSWORD")
	Configurations.DB_port = os.Getenv("DB_PORT")
	Configurations.DB_user = os.Getenv("DB_USER")
	Configurations.Access_token = os.Getenv("ACCESS_TOKEN")
	Configurations.Refresh_token = os.Getenv("REFRESH_TOKEN")
	Configurations.JwtSecret = os.Getenv("JWT_SECRET")

}
