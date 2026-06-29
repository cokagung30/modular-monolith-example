package middleware

import (
	"strings"

	"github.com/cokagung30/modular-monolith-example/internal/shared/response"
	"github.com/cokagung30/modular-monolith-example/internal/shared/utils"
	"github.com/gofiber/fiber/v2"
)

const (
	claimsKey = "claims"
)

// Middleware menyimpan dependensi yang dibutuhkan oleh semua middleware.
type Middleware struct {
	jwtSecret string
}

// New membuat instance Middleware baru.
func New(jwtSecret string) *Middleware {
	return &Middleware{jwtSecret: jwtSecret}
}

// Auth memvalidasi JWT token dari header Authorization dan menyimpan claims ke context.
func (m *Middleware) Auth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return response.Error(c, fiber.StatusUnauthorized, "token tidak ditemukan", nil)
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return response.Error(c, fiber.StatusUnauthorized, "format token tidak valid", nil)
		}

		claims, err := utils.ParseToken(parts[1], m.jwtSecret)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "token tidak valid atau sudah kadaluarsa", nil)
		}

		c.Locals(claimsKey, claims)
		return c.Next()
	}
}

// GetClaims mengambil claims dari Fiber context yang sudah diset oleh Auth middleware.
func GetClaims(c *fiber.Ctx) *utils.Claims {
	claims, _ := c.Locals(claimsKey).(*utils.Claims)
	return claims
}
