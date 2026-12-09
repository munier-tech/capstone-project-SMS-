package helpers

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {

	HashedPassword , err := bcrypt.GenerateFromPassword([]byte(password) , bcrypt.DefaultCost)
	if err != nil {
		return "" , errors.New("failed to hash password")
	}

	return string(HashedPassword) , nil

}


func ComparePassword(hashedPassword, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil{
		return errors.New("failed to compare passwords")
	}

	return nil
}