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

type EmployeeHandler struct {
	service   service.EmployeeService
	validator *validator.Validator
}

func NewEmployeeHandler(svc service.EmployeeService, v *validator.Validator) *EmployeeHandler {
	return &EmployeeHandler{service: svc, validator: v}
}

func (h *EmployeeHandler) GetAll(c *fiber.Ctx) error {
	params := pagination.ParseFromCtx(c)
	result, err := h.service.GetAll(c.Context(), params)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data karyawan", nil)
	}
	return response.Paginated(c, "berhasil mengambil data karyawan", result.Data, result.Meta)
}

func (h *EmployeeHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	result, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data karyawan", nil)
	}
	return response.Success(c, fiber.StatusOK, "berhasil mengambil data karyawan", result)
}

func (h *EmployeeHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateEmployeeRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Create(c.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrNIKExists) {
			return response.Error(c, fiber.StatusConflict, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal membuat data karyawan", nil)
	}
	return response.Success(c, fiber.StatusCreated, "karyawan berhasil ditambahkan", result)
}

func (h *EmployeeHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateEmployeeRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal memperbarui data karyawan", nil)
	}
	return response.Success(c, fiber.StatusOK, "karyawan berhasil diperbarui", result)
}

func (h *EmployeeHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.Delete(c.Context(), id); err != nil {
		if errors.Is(err, service.ErrEmployeeNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal menghapus karyawan", nil)
	}
	return response.Success(c, fiber.StatusOK, "karyawan berhasil dihapus", nil)
}
