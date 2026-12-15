package middlewares

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/munier-tech/capstone-project/infra"
)

type Claims struct {
	ID   int    `json:"id"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func Auth() gin.HandlerFunc {

	config := infra.Configurations
	jwtSecret := config.Access_token
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"message":   "authHeader not found",
			})
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"message":   "invalid authorization header",
			})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"message":   "invalid or expired accesstoken",
			})
			return
		}

		Email := claims.Subject
		role := claims.Role

		c.Set("id", claims.ID)
		c.Set("role", role)

		c.Set("email", Email)

		fmt.Println("AUTH SUCCESS")
		fmt.Println("Authenticated User", Email)
		fmt.Printf("Authenticated User ID Type: %T\n", claims.ID)

		c.Next()

	}
}

func RefreshTokenAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		slog.Info("REFRESH TOKEN MIDDLEWARE EXECUTED")
		config := infra.Configurations
		jwtSecret := config.Refresh_token
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"error":     "authHeader not found",
			})
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"error":     "invalid authHeader",
			})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			_, ok := t.Method.(*jwt.SigningMethodHMAC)

			if !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"error":     "invalid refresh token",
			})
			return
		}

		email := claims.Subject
		role := claims.Role

		if email == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"error":     "email not found in refresh token",
			})
			return
		}

		c.Set("email", email)
		c.Set("role", role)
		c.Next()
	}
}
