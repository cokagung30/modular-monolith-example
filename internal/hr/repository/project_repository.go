package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/cokagung30/modular-monolith-example/internal/hr/entity"
	"github.com/cokagung30/modular-monolith-example/internal/shared/pagination"
	"gorm.io/gorm"
)

var ErrProjectNotFound = errors.New("proyek tidak ditemukan")

type ProjectRepository interface {
	FindAll(ctx context.Context, params pagination.Params) ([]entity.Project, int64, error)
	FindByID(ctx context.Context, id string) (*entity.Project, error)
	Create(ctx context.Context, proj *entity.Project) error
	Update(ctx context.Context, proj *entity.Project) error
	Delete(ctx context.Context, id string) error
}

type projectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) FindAll(ctx context.Context, params pagination.Params) ([]entity.Project, int64, error) {
	var projects []entity.Project
	var total int64

	q := r.db.WithContext(ctx).Model(&entity.Project{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("projectRepository.FindAll: %w", err)
	}
	if err := q.Offset(params.Offset()).Limit(params.PerPage).Order("created_at DESC").Find(&projects).Error; err != nil {
		return nil, 0, fmt.Errorf("projectRepository.FindAll: %w", err)
	}

	return projects, total, nil
}

func (r *projectRepository) FindByID(ctx context.Context, id string) (*entity.Project, error) {
	var proj entity.Project
	if err := r.db.WithContext(ctx).First(&proj, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("projectRepository.FindByID: %w", err)
	}
	return &proj, nil
}

func (r *projectRepository) Create(ctx context.Context, proj *entity.Project) error {
	if err := r.db.WithContext(ctx).Create(proj).Error; err != nil {
		return fmt.Errorf("projectRepository.Create: %w", err)
	}
	return nil
}

func (r *projectRepository) Update(ctx context.Context, proj *entity.Project) error {
	if err := r.db.WithContext(ctx).Save(proj).Error; err != nil {
		return fmt.Errorf("projectRepository.Update: %w", err)
	}
	return nil
}

func (r *projectRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.Project{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("projectRepository.Delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrProjectNotFound
	}
	return nil
}
