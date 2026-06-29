package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cokagung30/modular-monolith-example/internal/hr/dto"
	"github.com/cokagung30/modular-monolith-example/internal/hr/entity"
	"github.com/cokagung30/modular-monolith-example/internal/hr/repository"
	"github.com/cokagung30/modular-monolith-example/internal/shared/pagination"
)

var ErrProjectNotFound = errors.New("proyek tidak ditemukan")

type ProjectService interface {
	GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[dto.ProjectResponse], error)
	GetByID(ctx context.Context, id string) (*dto.ProjectResponse, error)
	Create(ctx context.Context, req dto.CreateProjectRequest) (*dto.ProjectResponse, error)
	Update(ctx context.Context, id string, req dto.UpdateProjectRequest) (*dto.ProjectResponse, error)
	Delete(ctx context.Context, id string) error
}

type projectServiceImpl struct {
	repo repository.ProjectRepository
}

func NewProjectService(repo repository.ProjectRepository) ProjectService {
	return &projectServiceImpl{repo: repo}
}

func (s *projectServiceImpl) GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[dto.ProjectResponse], error) {
	projects, total, err := s.repo.FindAll(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("projectService.GetAll: %w", err)
	}

	items := make([]dto.ProjectResponse, len(projects))
	for i, p := range projects {
		items[i] = toProjectResponse(&p)
	}

	return &pagination.Result[dto.ProjectResponse]{
		Data: items,
		Meta: pagination.BuildMeta(params, total),
	}, nil
}

func (s *projectServiceImpl) GetByID(ctx context.Context, id string) (*dto.ProjectResponse, error) {
	proj, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrProjectNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("projectService.GetByID: %w", err)
	}
	resp := toProjectResponse(proj)
	return &resp, nil
}

func (s *projectServiceImpl) Create(ctx context.Context, req dto.CreateProjectRequest) (*dto.ProjectResponse, error) {
	startDate, _ := time.Parse("2006-01-02", req.StartDate)

	proj := &entity.Project{
		Name:        req.Name,
		Description: req.Description,
		StartDate:   startDate,
		Status:      req.Status,
	}

	if req.EndDate != "" {
		t, _ := time.Parse("2006-01-02", req.EndDate)
		proj.EndDate = &t
	}

	if err := s.repo.Create(ctx, proj); err != nil {
		return nil, fmt.Errorf("projectService.Create: %w", err)
	}

	resp := toProjectResponse(proj)
	return &resp, nil
}

func (s *projectServiceImpl) Update(ctx context.Context, id string, req dto.UpdateProjectRequest) (*dto.ProjectResponse, error) {
	proj, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrProjectNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("projectService.Update: %w", err)
	}

	if req.Name != "" {
		proj.Name = req.Name
	}
	if req.Description != "" {
		proj.Description = req.Description
	}
	if req.StartDate != "" {
		t, _ := time.Parse("2006-01-02", req.StartDate)
		proj.StartDate = t
	}
	if req.EndDate != "" {
		t, _ := time.Parse("2006-01-02", req.EndDate)
		proj.EndDate = &t
	}
	if req.Status != "" {
		proj.Status = req.Status
	}

	if err := s.repo.Update(ctx, proj); err != nil {
		return nil, fmt.Errorf("projectService.Update: %w", err)
	}

	resp := toProjectResponse(proj)
	return &resp, nil
}

func (s *projectServiceImpl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrProjectNotFound) {
			return ErrProjectNotFound
		}
		return fmt.Errorf("projectService.Delete: %w", err)
	}
	return nil
}

func toProjectResponse(p *entity.Project) dto.ProjectResponse {
	resp := dto.ProjectResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		StartDate:   p.StartDate.Format("2006-01-02"),
		Status:      p.Status,
		CreatedAt:   p.CreatedAt,
	}
	if p.EndDate != nil {
		s := p.EndDate.Format("2006-01-02")
		resp.EndDate = &s
	}
	return resp
}
