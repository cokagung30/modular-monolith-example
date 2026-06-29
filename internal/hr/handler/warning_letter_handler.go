package handler

import (
	"errors"

	"github.com/cokagung30/modular-monolith-example/internal/hr/dto"
	"github.com/cokagung30/modular-monolith-example/internal/hr/service"
	"github.com/cokagung30/modular-monolith-example/internal/shared/pagination"
	"github.com/cokagung30/modular-monolith-example/internal/shared/response"
	"github.com/cokagung30/modular-monolith-example/internal/shared/validator"
	"github.com/gofiber/fiber/v2"
)

type WarningLetterHandler struct {
	service   service.WarningLetterService
	validator *validator.Validator
}

func NewWarningLetterHandler(svc service.WarningLetterService, v *validator.Validator) *WarningLetterHandler {
	return &WarningLetterHandler{service: svc, validator: v}
}

func (h *WarningLetterHandler) GetAll(c *fiber.Ctx) error {
	employeeID := c.Query("employee_id")
	params := pagination.ParseFromCtx(c)
	result, err := h.service.GetAll(c.Context(), employeeID, params)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data surat peringatan", nil)
	}
	return response.Paginated(c, "berhasil mengambil data surat peringatan", result.Data, result.Meta)
}

func (h *WarningLetterHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	result, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrWarningLetterNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data surat peringatan", nil)
	}
	return response.Success(c, fiber.StatusOK, "berhasil mengambil data surat peringatan", result)
}

func (h *WarningLetterHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateWarningLetterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Create(c.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrLetterNumberExists) {
			return response.Error(c, fiber.StatusConflict, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal membuat surat peringatan", nil)
	}
	return response.Success(c, fiber.StatusCreated, "surat peringatan berhasil dibuat", result)
}

func (h *WarningLetterHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateWarningLetterRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, service.ErrWarningLetterNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		if errors.Is(err, service.ErrLetterNumberExists) {
			return response.Error(c, fiber.StatusConflict, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal memperbarui surat peringatan", nil)
	}
	return response.Success(c, fiber.StatusOK, "surat peringatan berhasil diperbarui", result)
}

func (h *WarningLetterHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.Delete(c.Context(), id); err != nil {
		if errors.Is(err, service.ErrWarningLetterNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal menghapus surat peringatan", nil)
	}
	return response.Success(c, fiber.StatusOK, "surat peringatan berhasil dihapus", nil)
}
