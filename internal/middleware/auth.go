package middleware

import (
	"net/http"
	"strings"

	"api-golang/internal/infrastructure/auth"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		header := c.GetHeader("Authorization")

		if header == "" {

			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Token requerido",
				},
			)

			c.Abort()
			return
		}

		tokenString := strings.Replace(
			header,
			"Bearer ",
			"",
			1,
		)

		_, err := auth.ValidateToken(tokenString)

		if err != nil {

			c.JSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Token inválido",
				},
			)

			c.Abort()
			return
		}

		c.Next()
	}
}
