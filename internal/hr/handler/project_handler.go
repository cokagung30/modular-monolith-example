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

type ProjectHandler struct {
	service   service.ProjectService
	validator *validator.Validator
}

func NewProjectHandler(svc service.ProjectService, v *validator.Validator) *ProjectHandler {
	return &ProjectHandler{service: svc, validator: v}
}

func (h *ProjectHandler) GetAll(c *fiber.Ctx) error {
	params := pagination.ParseFromCtx(c)
	result, err := h.service.GetAll(c.Context(), params)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data proyek", nil)
	}
	return response.Paginated(c, "berhasil mengambil data proyek", result.Data, result.Meta)
}

func (h *ProjectHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	result, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal mengambil data proyek", nil)
	}
	return response.Success(c, fiber.StatusOK, "berhasil mengambil data proyek", result)
}

func (h *ProjectHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Create(c.Context(), req)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "gagal membuat proyek", nil)
	}
	return response.Success(c, fiber.StatusCreated, "proyek berhasil dibuat", result)
}

func (h *ProjectHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req dto.UpdateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "format request tidak valid", nil)
	}
	if errs := h.validator.Validate(req); errs != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "validasi gagal", errs)
	}

	result, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal memperbarui proyek", nil)
	}
	return response.Success(c, fiber.StatusOK, "proyek berhasil diperbarui", result)
}

func (h *ProjectHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.service.Delete(c.Context(), id); err != nil {
		if errors.Is(err, service.ErrProjectNotFound) {
			return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "gagal menghapus proyek", nil)
	}
	return response.Success(c, fiber.StatusOK, "proyek berhasil dihapus", nil)
}
