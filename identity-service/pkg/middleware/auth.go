package middleware

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"

	"inventory/identity-service/internal/service"
)

func Protected(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "missing authorization header")
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid authorization format")
		}

		tokenString := parts[1]
		claims := &service.JWTClaims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid or expired token")
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("tenant_id", claims.TenantID)
		c.Locals("role", claims.Role)
		return c.Next()
	}
}

func ValidateRegistrationKey() fiber.Handler {
	requiredKey := os.Getenv("TENANT_REGISTRATION_KEY")
	return func(c *fiber.Ctx) error {
		if requiredKey == "" {
			return c.Next()
		}

		clientKey := c.Get("X-Setup-Key")
		if clientKey == "" || clientKey != requiredKey {
			return fiber.NewError(fiber.StatusForbidden, "invalid or missing registration key")
		}

		return c.Next()
	}
}
