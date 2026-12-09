package helpers

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)


func GenerateTokens(ID int, subject, secret string, exp int64) (*string, error) {
	claims := jwt.MapClaims{
		"id" : ID,
		"sub" : subject,
		"nbf" : time.Now().Unix(),
		"exp" : exp,
		"iat" : time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256 , claims)

	accessToken , err := token.SignedString([]byte(secret))

	if err != nil {
	return nil , err
	}

	return &accessToken , nil

}