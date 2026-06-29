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

var (
	ErrWarningLetterNotFound    = errors.New("surat peringatan tidak ditemukan")
	ErrLetterNumberExists       = errors.New("nomor surat sudah digunakan")
)

type WarningLetterService interface {
	GetAll(ctx context.Context, employeeID string, params pagination.Params) (*pagination.Result[dto.WarningLetterResponse], error)
	GetByID(ctx context.Context, id string) (*dto.WarningLetterResponse, error)
	Create(ctx context.Context, req dto.CreateWarningLetterRequest) (*dto.WarningLetterResponse, error)
	Update(ctx context.Context, id string, req dto.UpdateWarningLetterRequest) (*dto.WarningLetterResponse, error)
	Delete(ctx context.Context, id string) error
}

type warningLetterServiceImpl struct {
	repo repository.WarningLetterRepository
}

func NewWarningLetterService(repo repository.WarningLetterRepository) WarningLetterService {
	return &warningLetterServiceImpl{repo: repo}
}

func (s *warningLetterServiceImpl) GetAll(ctx context.Context, employeeID string, params pagination.Params) (*pagination.Result[dto.WarningLetterResponse], error) {
	letters, total, err := s.repo.FindAll(ctx, employeeID, params)
	if err != nil {
		return nil, fmt.Errorf("warningLetterService.GetAll: %w", err)
	}

	items := make([]dto.WarningLetterResponse, len(letters))
	for i, wl := range letters {
		items[i] = toWarningLetterResponse(&wl)
	}

	return &pagination.Result[dto.WarningLetterResponse]{
		Data: items,
		Meta: pagination.BuildMeta(params, total),
	}, nil
}

func (s *warningLetterServiceImpl) GetByID(ctx context.Context, id string) (*dto.WarningLetterResponse, error) {
	wl, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrWarningLetterNotFound) {
			return nil, ErrWarningLetterNotFound
		}
		return nil, fmt.Errorf("warningLetterService.GetByID: %w", err)
	}
	resp := toWarningLetterResponse(wl)
	return &resp, nil
}

func (s *warningLetterServiceImpl) Create(ctx context.Context, req dto.CreateWarningLetterRequest) (*dto.WarningLetterResponse, error) {
	exists, err := s.repo.ExistsByLetterNumber(ctx, req.LetterNumber)
	if err != nil {
		return nil, fmt.Errorf("warningLetterService.Create: %w", err)
	}
	if exists {
		return nil, ErrLetterNumberExists
	}

	issuedAt, _ := time.Parse("2006-01-02", req.IssuedAt)

	wl := &entity.WarningLetter{
		EmployeeID:   req.EmployeeID,
		LetterNumber: req.LetterNumber,
		Type:         req.Type,
		Reason:       req.Reason,
		IssuedAt:     issuedAt,
	}

	if req.ExpiresAt != "" {
		t, _ := time.Parse("2006-01-02", req.ExpiresAt)
		wl.ExpiresAt = &t
	}

	if err := s.repo.Create(ctx, wl); err != nil {
		return nil, fmt.Errorf("warningLetterService.Create: %w", err)
	}

	created, err := s.repo.FindByID(ctx, wl.ID)
	if err != nil {
		return nil, fmt.Errorf("warningLetterService.Create: %w", err)
	}

	resp := toWarningLetterResponse(created)
	return &resp, nil
}

func (s *warningLetterServiceImpl) Update(ctx context.Context, id string, req dto.UpdateWarningLetterRequest) (*dto.WarningLetterResponse, error) {
	wl, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrWarningLetterNotFound) {
			return nil, ErrWarningLetterNotFound
		}
		return nil, fmt.Errorf("warningLetterService.Update: %w", err)
	}

	if req.LetterNumber != "" && req.LetterNumber != wl.LetterNumber {
		exists, err := s.repo.ExistsByLetterNumber(ctx, req.LetterNumber)
		if err != nil {
			return nil, fmt.Errorf("warningLetterService.Update: %w", err)
		}
		if exists {
			return nil, ErrLetterNumberExists
		}
		wl.LetterNumber = req.LetterNumber
	}
	if req.Type != "" {
		wl.Type = req.Type
	}
	if req.Reason != "" {
		wl.Reason = req.Reason
	}
	if req.IssuedAt != "" {
		t, _ := time.Parse("2006-01-02", req.IssuedAt)
		wl.IssuedAt = t
	}
	if req.ExpiresAt != "" {
		t, _ := time.Parse("2006-01-02", req.ExpiresAt)
		wl.ExpiresAt = &t
	}

	if err := s.repo.Update(ctx, wl); err != nil {
		return nil, fmt.Errorf("warningLetterService.Update: %w", err)
	}

	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("warningLetterService.Update: %w", err)
	}

	resp := toWarningLetterResponse(updated)
	return &resp, nil
}

func (s *warningLetterServiceImpl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrWarningLetterNotFound) {
			return ErrWarningLetterNotFound
		}
		return fmt.Errorf("warningLetterService.Delete: %w", err)
	}
	return nil
}

func toWarningLetterResponse(wl *entity.WarningLetter) dto.WarningLetterResponse {
	resp := dto.WarningLetterResponse{
		ID:           wl.ID,
		EmployeeID:   wl.EmployeeID,
		EmployeeName: wl.Employee.FullName,
		LetterNumber: wl.LetterNumber,
		Type:         wl.Type,
		Reason:       wl.Reason,
		IssuedAt:     wl.IssuedAt.Format("2006-01-02"),
		CreatedAt:    wl.CreatedAt,
	}
	if wl.ExpiresAt != nil {
		s := wl.ExpiresAt.Format("2006-01-02")
		resp.ExpiresAt = &s
	}
	return resp
}
