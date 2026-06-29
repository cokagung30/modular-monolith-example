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

type DepartmentHandler struct {
	service   service.DepartmentService
	validator *validator.Validator
}

func NewDepartmentHandler(svc service.DepartmentService, v *validator.Validator) *DepartmentHandler {
	return &DepartmentHandler{service: svc, validator: v}
}

func (h *DepartmentHandler) GetAll(c *fiber.Ctx) error {
	params := pagination.ParseFromCtx(c)
	result, err := h.service.GetAll(c.Context(), params)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data departemen", nil)
	}
	return response.Paginated(c, "berhasil mengambil data departemen", result.Data, result.Meta)
}

func (h *DepartmentHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	result, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrDepartmentNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data departemen", nil)
	}
	return response.Success(c, fiber.StatusOK, "berhasil mengambil data departemen", result)
}

func (h *DepartmentHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateDepartmentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Create(c.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrDepartmentNameExists) {
			return response.Error(c, fiber.StatusConflict, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal membuat departemen", nil)
	}
	return response.Success(c, fiber.StatusCreated, "departemen berhasil dibuat", result)
}

func (h *DepartmentHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateDepartmentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, service.ErrDepartmentNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		if errors.Is(err, service.ErrDepartmentNameExists) {
			return response.Error(c, fiber.StatusConflict, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal memperbarui departemen", nil)
	}
	return response.Success(c, fiber.StatusOK, "departemen berhasil diperbarui", result)
}

func (h *DepartmentHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.Delete(c.Context(), id); err != nil {
		if errors.Is(err, service.ErrDepartmentNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal menghapus departemen", nil)
	}
	return response.Success(c, fiber.StatusOK, "departemen berhasil dihapus", nil)
}
