package handler

import (
	"errors"

	"github.com/cokagung30/modular-monolith-example/internal/auth/dto"
	"github.com/cokagung30/modular-monolith-example/internal/auth/service"
	"github.com/cokagung30/modular-monolith-example/internal/shared/response"
	"github.com/cokagung30/modular-monolith-example/internal/shared/validator"
	"github.com/gofiber/fiber/v2"
)

// AuthHandler menangani HTTP request untuk endpoint autentikasi.
type AuthHandler struct {
	service   service.AuthService
	validator *validator.Validator
}

// NewAuthHandler membuat instance baru AuthHandler.
func NewAuthHandler(svc service.AuthService, v *validator.Validator) *AuthHandler {
	return &AuthHandler{service: svc, validator: v}
}

// Login memproses request login dan mengembalikan JWT token jika berhasil.
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}

	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Login(c.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return response.Error(c, fiber.StatusUnauthorized, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "terjadi kesalahan pada server", nil)
	}

	return response.Success(c, fiber.StatusOK, "login berhasil", result)
}
