package helpers

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/munier-tech/capstone-project/models"
)

func GenerateTokens(ID int, subject, secret string, exp int64, role models.Role) (*string, error) {
	claims := jwt.MapClaims{
		"id":   ID,
		"sub":  subject,
		"nbf":  time.Now().Unix(),
		"exp":  exp,
		"iat":  time.Now().Unix(),
		"role": role,
	}

	tokenStr := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	token, err := tokenStr.SignedString([]byte(secret))

	if err != nil {
		return nil, err
	}

	return &token, nil

}
