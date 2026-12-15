package middlewares

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
)

func RequiredRole(allowedRole ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")

		if role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"isSuccess": false,
				"message":   "you dont have the permission to access this action",
			})
			return
		}

		// for _, allowedRole := range allowedRole {
		// 	if role == allowedRole {
		// 		c.Next()
		// 		return
		// 	}
		// }

		if slices.Contains(allowedRole, role) {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"message":   "you dont have the permission to access this action",
		})
	}
}
