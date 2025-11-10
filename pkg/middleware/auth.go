package middleware

import (
	"context"
	"e-commerce-microservices/pkg/auth"
	"e-commerce-microservices/pkg/contextkeys"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func AuthorizeJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		authCookie, err := c.Cookie("token")
		if err != nil || authCookie == "" {
			c.Set("userID", uuid.Nil)
			c.Next()
			return
		}

		token, err := auth.ValidateToken(authCookie)
		if err != nil {
			c.Set("userID", uuid.Nil)
			c.Next()
			return
		}

		if claims, ok := token.Claims.(*auth.JWTCustomClaims); ok && token.Valid {
			c.Set("userID", claims.UserID)
			ctxWithVal := context.WithValue(c.Request.Context(), contextkeys.UserIDKey, claims.UserID)

			c.Request = c.Request.WithContext(ctxWithVal)
		} else {
			c.Set("userID", uuid.Nil)
		}

		c.Next()
	}
}
