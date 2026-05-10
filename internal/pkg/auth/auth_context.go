package auth

import (
	"context"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
)

type contextKey string

const (
	userEmailKey contextKey = "user_email"
)

func WithUserEmail(ctx context.Context, email string) context.Context {
	return context.WithValue(ctx, userEmailKey, email)
}

func GetUserEmailFromContext(ctx context.Context) (string, error) {
	email, ok := ctx.Value(userEmailKey).(string)
	if !ok || email == "" {
		return "", customErrors.NewUnAuthorizedError("user not authenticated")
	}
	return email, nil
}
