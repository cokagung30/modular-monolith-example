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

type PositionHandler struct {
	service   service.PositionService
	validator *validator.Validator
}

func NewPositionHandler(svc service.PositionService, v *validator.Validator) *PositionHandler {
	return &PositionHandler{service: svc, validator: v}
}

func (h *PositionHandler) GetAll(c *fiber.Ctx) error {
	departmentID := c.Query("department_id")
	params := pagination.ParseFromCtx(c)
	result, err := h.service.GetAll(c.Context(), departmentID, params)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data jabatan", nil)
	}
	return response.Paginated(c, "berhasil mengambil data jabatan", result.Data, result.Meta)
}

func (h *PositionHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	result, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrPositionNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data jabatan", nil)
	}
	return response.Success(c, fiber.StatusOK, "berhasil mengambil data jabatan", result)
}

func (h *PositionHandler) Create(c *fiber.Ctx) error {
	var req dto.CreatePositionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Create(c.Context(), req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "gagal membuat jabatan", nil)
	}
	return response.Success(c, fiber.StatusCreated, "jabatan berhasil dibuat", result)
}

func (h *PositionHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdatePositionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, service.ErrPositionNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal memperbarui jabatan", nil)
	}
	return response.Success(c, fiber.StatusOK, "jabatan berhasil diperbarui", result)
}

func (h *PositionHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.Delete(c.Context(), id); err != nil {
		if errors.Is(err, service.ErrPositionNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal menghapus jabatan", nil)
	}
	return response.Success(c, fiber.StatusOK, "jabatan berhasil dihapus", nil)
}
