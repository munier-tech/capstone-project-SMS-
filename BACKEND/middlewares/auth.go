package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/munier-tech/capstone-project/infra"
)

type Claims struct {
	claims string
	jwt.Claims
}

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		config := infra.Configurations
		jwtSecret := config.Access_token
		authHeader := c.GetHeader("authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"message":   "authHeader not found : UNAUTHORIZED",
			})
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"message":   "invalid authHeader : UNAUTHORIZED",
			})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims := Claims{}

		token , err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized , gin.H{
				"isSuccess" : false,
				"message" : "invalid or expired accessToken",
			})
			return
		}

		c.Next()

	}
}
