package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/knetic0/gocloak-integration/pkg/config"
)

type AuthError string

const ContextKey string = "user"

const (
	ErrTokenExpired AuthError = "Token expired"
	ErrInvalidToken AuthError = "Invalid token"
)

func (e AuthError) Error() string {
	return string(e)
}

type KeycloakMiddleware struct {
	jwks   keyfunc.Keyfunc
	issuer string
}

type KeycloakClaims struct {
	RealmAccess       RealmAccess `json:"realm_access"`
	PreferredUsername string      `json:"preferred_username,omitempty"`
	Email             string      `json:"email,omitempty"`
	jwt.RegisteredClaims
}

type RealmAccess struct {
	Roles []string `json:"roles"`
}

func NewKeycloakMiddleware(config *config.KeycloakConfig) (*KeycloakMiddleware, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	jwksURL := config.AuthServerUrl + "/realms/" + config.Realm + "/protocol/openid-connect/certs"

	jwks, err := keyfunc.NewDefaultCtx(ctx, []string{jwksURL})
	if err != nil {
		return nil, err
	}

	issuer := config.AuthServerUrl + "/realms/" + config.Realm

	return &KeycloakMiddleware{jwks: jwks, issuer: issuer}, nil
}

func (k *KeycloakMiddleware) JwtMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if strings.TrimSpace(authHeader) == "" {
			return fiber.ErrUnauthorized
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims := &KeycloakClaims{}

		token, err := jwt.ParseWithClaims(
			tokenString,
			claims,
			k.jwks.Keyfunc,
			jwt.WithIssuer(k.issuer),
		)

		if err != nil {
			if errors.Is(err, jwt.ErrTokenExpired) {
				return fiber.NewError(fiber.ErrUnauthorized.Code, ErrTokenExpired.Error())
			}
			return fiber.NewError(fiber.ErrUnauthorized.Code, ErrInvalidToken.Error())
		}

		if !token.Valid {
			return fiber.NewError(fiber.ErrUnauthorized.Code, ErrInvalidToken.Error())
		}

		c.Locals(ContextKey, claims)

		return c.Next()
	}
}
