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

var ErrPositionNotFound = errors.New("jabatan tidak ditemukan")

type PositionService interface {
	GetAll(ctx context.Context, departmentID string, params pagination.Params) (*pagination.Result[dto.PositionResponse], error)
	GetByID(ctx context.Context, id string) (*dto.PositionResponse, error)
	Create(ctx context.Context, req dto.CreatePositionRequest) (*dto.PositionResponse, error)
	Update(ctx context.Context, id string, req dto.UpdatePositionRequest) (*dto.PositionResponse, error)
	Delete(ctx context.Context, id string) error
}

type positionServiceImpl struct {
	repo repository.PositionRepository
}

func NewPositionService(repo repository.PositionRepository) PositionService {
	return &positionServiceImpl{repo: repo}
}

func (s *positionServiceImpl) GetAll(ctx context.Context, departmentID string, params pagination.Params) (*pagination.Result[dto.PositionResponse], error) {
	positions, total, err := s.repo.FindAll(ctx, departmentID, params)
	if err != nil {
		return nil, fmt.Errorf("positionService.GetAll: %w", err)
	}

	items := make([]dto.PositionResponse, len(positions))
	for i, p := range positions {
		items[i] = toPositionResponse(&p)
	}

	return &pagination.Result[dto.PositionResponse]{
		Data: items,
		Meta: pagination.BuildMeta(params, total),
	}, nil
}

func (s *positionServiceImpl) GetByID(ctx context.Context, id string) (*dto.PositionResponse, error) {
	pos, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrPositionNotFound) {
			return nil, ErrPositionNotFound
		}
		return nil, fmt.Errorf("positionService.GetByID: %w", err)
	}
	resp := toPositionResponse(pos)
	return &resp, nil
}

func (s *positionServiceImpl) Create(ctx context.Context, req dto.CreatePositionRequest) (*dto.PositionResponse, error) {
	pos := &entity.Position{
		Name:         req.Name,
		Description:  req.Description,
		DepartmentID: req.DepartmentID,
	}
	if err := s.repo.Create(ctx, pos); err != nil {
		return nil, fmt.Errorf("positionService.Create: %w", err)
	}

	created, err := s.repo.FindByID(ctx, pos.ID)
	if err != nil {
		return nil, fmt.Errorf("positionService.Create: %w", err)
	}

	resp := toPositionResponse(created)
	return &resp, nil
}

func (s *positionServiceImpl) Update(ctx context.Context, id string, req dto.UpdatePositionRequest) (*dto.PositionResponse, error) {
	pos, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrPositionNotFound) {
			return nil, ErrPositionNotFound
		}
		return nil, fmt.Errorf("positionService.Update: %w", err)
	}

	if req.Name != "" {
		pos.Name = req.Name
	}
	if req.Description != "" {
		pos.Description = req.Description
	}
	if req.DepartmentID != "" {
		pos.DepartmentID = req.DepartmentID
	}

	if err := s.repo.Update(ctx, pos); err != nil {
		return nil, fmt.Errorf("positionService.Update: %w", err)
	}

	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("positionService.Update: %w", err)
	}

	resp := toPositionResponse(updated)
	return &resp, nil
}

func (s *positionServiceImpl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrPositionNotFound) {
			return ErrPositionNotFound
		}
		return fmt.Errorf("positionService.Delete: %w", err)
	}
	return nil
}

func toPositionResponse(p *entity.Position) dto.PositionResponse {
	return dto.PositionResponse{
		ID:             p.ID,
		Name:           p.Name,
		Description:    p.Description,
		DepartmentID:   p.DepartmentID,
		DepartmentName: p.Department.Name,
		CreatedAt:      p.CreatedAt,
	}
}
