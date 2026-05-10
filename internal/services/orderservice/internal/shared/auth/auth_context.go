package auth

import (
	"context"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"

	"github.com/golang-jwt/jwt"
	"github.com/labstack/echo/v4"
)

type contextKey string

const userIdentityKey contextKey = "user_identity"

type UserIdentity struct {
	AccountEmail string
	UserID       string
}

func WithUserIdentity(ctx context.Context, identity *UserIdentity) context.Context {
	return context.WithValue(ctx, userIdentityKey, identity)
}

func UserIdentityFromContext(ctx context.Context) (*UserIdentity, error) {
	identity, ok := ctx.Value(userIdentityKey).(*UserIdentity)
	if !ok || identity == nil {
		return nil, customErrors.NewUnAuthorizedError("user identity not found in context")
	}
	if identity.AccountEmail == "" {
		return nil, customErrors.NewUnAuthorizedError("user email not found in context")
	}
	return identity, nil
}

func MustUserIdentityFromContext(ctx context.Context) *UserIdentity {
	identity, err := UserIdentityFromContext(ctx)
	if err != nil {
		panic(err)
	}
	return identity
}

func UserIdentityFromEchoContext(c echo.Context) (*UserIdentity, error) {
	if userVal := c.Get("user"); userVal != nil {
		if token, ok := userVal.(*jwt.Token); ok {
			if claims, ok := token.Claims.(jwt.MapClaims); ok {
				identity := &UserIdentity{}
				if email, ok := claims["email"].(string); ok {
					identity.AccountEmail = email
				}
				if sub, ok := claims["sub"].(string); ok {
					identity.UserID = sub
				}
				if identity.AccountEmail != "" {
					return identity, nil
				}
			}
		}
	}

	if email := c.Request().Header.Get("X-User-Email"); email != "" {
		return &UserIdentity{
			AccountEmail: email,
			UserID:       c.Request().Header.Get("X-User-Id"),
		}, nil
	}

	return nil, customErrors.NewUnAuthorizedError("user identity not found in echo context")
}

func AuthContextMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			identity, err := UserIdentityFromEchoContext(c)
			if err != nil {
				return err
			}

			ctx := WithUserIdentity(c.Request().Context(), identity)
			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}
