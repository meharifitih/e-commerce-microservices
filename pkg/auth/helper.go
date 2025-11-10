package auth

import (
	"context"
	"e-commerce-microservices/pkg/contextkeys"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetUserId(ctx context.Context, abort bool) uuid.UUID {
	userId, err := GetUserIdInt(ctx, abort)
	if err != nil {
		return uuid.Nil
	}
	return userId
}

func GetUserIdInt(ctx context.Context, abort bool) (uuid.UUID, error) {
	accountId, ok := ctx.Value(contextkeys.UserIDKey).(uuid.UUID)
	if !ok {
		if abort {
			ginContext, _ := ctx.Value(contextkeys.UserIDKey).(*gin.Context)
			ginContext.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized",
			})
		}
		return uuid.Nil, errors.New("UserId not found in context")
	}
	return accountId, nil
}
