package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/cokagung30/modular-monolith-example/internal/hr/dto"
	"github.com/cokagung30/modular-monolith-example/internal/hr/entity"
	"github.com/cokagung30/modular-monolith-example/internal/hr/repository"
	"github.com/cokagung30/modular-monolith-example/internal/shared/pagination"
)

var (
	ErrDepartmentNotFound = errors.New("departemen tidak ditemukan")
	ErrDepartmentNameExists = errors.New("nama departemen sudah digunakan")
)

type DepartmentService interface {
	GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[dto.DepartmentResponse], error)
	GetByID(ctx context.Context, id string) (*dto.DepartmentResponse, error)
	Create(ctx context.Context, req dto.CreateDepartmentRequest) (*dto.DepartmentResponse, error)
	Update(ctx context.Context, id string, req dto.UpdateDepartmentRequest) (*dto.DepartmentResponse, error)
	Delete(ctx context.Context, id string) error
}

type departmentServiceImpl struct {
	repo repository.DepartmentRepository
}

func NewDepartmentService(repo repository.DepartmentRepository) DepartmentService {
	return &departmentServiceImpl{repo: repo}
}

func (s *departmentServiceImpl) GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[dto.DepartmentResponse], error) {
	depts, total, err := s.repo.FindAll(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("departmentService.GetAll: %w", err)
	}

	items := make([]dto.DepartmentResponse, len(depts))
	for i, d := range depts {
		items[i] = toDepartmentResponse(&d)
	}

	return &pagination.Result[dto.DepartmentResponse]{
		Data: items,
		Meta: pagination.BuildMeta(params, total),
	}, nil
}

func (s *departmentServiceImpl) GetByID(ctx context.Context, id string) (*dto.DepartmentResponse, error) {
	dept, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrDepartmentNotFound) {
			return nil, ErrDepartmentNotFound
		}
		return nil, fmt.Errorf("departmentService.GetByID: %w", err)
	}
	resp := toDepartmentResponse(dept)
	return &resp, nil
}

func (s *departmentServiceImpl) Create(ctx context.Context, req dto.CreateDepartmentRequest) (*dto.DepartmentResponse, error) {
	exists, err := s.repo.ExistsByName(ctx, req.Name)
	if err != nil {
		return nil, fmt.Errorf("departmentService.Create: %w", err)
	}
	if exists {
		return nil, ErrDepartmentNameExists
	}

	dept := &entity.Department{
		Name:        req.Name,
		Description: req.Description,
	}
	if err := s.repo.Create(ctx, dept); err != nil {
		return nil, fmt.Errorf("departmentService.Create: %w", err)
	}

	resp := toDepartmentResponse(dept)
	return &resp, nil
}

func (s *departmentServiceImpl) Update(ctx context.Context, id string, req dto.UpdateDepartmentRequest) (*dto.DepartmentResponse, error) {
	dept, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrDepartmentNotFound) {
			return nil, ErrDepartmentNotFound
		}
		return nil, fmt.Errorf("departmentService.Update: %w", err)
	}

	if req.Name != "" && req.Name != dept.Name {
		exists, err := s.repo.ExistsByName(ctx, req.Name)
		if err != nil {
			return nil, fmt.Errorf("departmentService.Update: %w", err)
		}
		if exists {
			return nil, ErrDepartmentNameExists
		}
		dept.Name = req.Name
	}
	if req.Description != "" {
		dept.Description = req.Description
	}

	if err := s.repo.Update(ctx, dept); err != nil {
		return nil, fmt.Errorf("departmentService.Update: %w", err)
	}

	resp := toDepartmentResponse(dept)
	return &resp, nil
}

func (s *departmentServiceImpl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrDepartmentNotFound) {
			return ErrDepartmentNotFound
		}
		return fmt.Errorf("departmentService.Delete: %w", err)
	}
	return nil
}

func toDepartmentResponse(d *entity.Department) dto.DepartmentResponse {
	return dto.DepartmentResponse{
		ID:          d.ID,
		Name:        d.Name,
		Description: d.Description,
		CreatedAt:   d.CreatedAt,
	}
}
