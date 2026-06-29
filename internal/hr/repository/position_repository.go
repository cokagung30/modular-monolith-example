package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/cokagung30/modular-monolith-example/internal/hr/entity"
	"github.com/cokagung30/modular-monolith-example/internal/shared/pagination"
	"gorm.io/gorm"
)

var ErrPositionNotFound = errors.New("jabatan tidak ditemukan")

type PositionRepository interface {
	FindAll(ctx context.Context, departmentID string, params pagination.Params) ([]entity.Position, int64, error)
	FindByID(ctx context.Context, id string) (*entity.Position, error)
	Create(ctx context.Context, pos *entity.Position) error
	Update(ctx context.Context, pos *entity.Position) error
	Delete(ctx context.Context, id string) error
}

type positionRepository struct {
	db *gorm.DB
}

func NewPositionRepository(db *gorm.DB) PositionRepository {
	return &positionRepository{db: db}
}

func (r *positionRepository) FindAll(ctx context.Context, departmentID string, params pagination.Params) ([]entity.Position, int64, error) {
	var positions []entity.Position
	var total int64

	q := r.db.WithContext(ctx).Model(&entity.Position{}).Preload("Department")
	if departmentID != "" {
		q = q.Where("department_id = ?", departmentID)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("positionRepository.FindAll: %w", err)
	}
	if err := q.Offset(params.Offset()).Limit(params.PerPage).Order("name ASC").Find(&positions).Error; err != nil {
		return nil, 0, fmt.Errorf("positionRepository.FindAll: %w", err)
	}

	return positions, total, nil
}

func (r *positionRepository) FindByID(ctx context.Context, id string) (*entity.Position, error) {
	var pos entity.Position
	if err := r.db.WithContext(ctx).Preload("Department").First(&pos, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPositionNotFound
		}
		return nil, fmt.Errorf("positionRepository.FindByID: %w", err)
	}
	return &pos, nil
}

func (r *positionRepository) Create(ctx context.Context, pos *entity.Position) error {
	if err := r.db.WithContext(ctx).Create(pos).Error; err != nil {
		return fmt.Errorf("positionRepository.Create: %w", err)
	}
	return nil
}

func (r *positionRepository) Update(ctx context.Context, pos *entity.Position) error {
	pos.Department = entity.Department{}
	if err := r.db.WithContext(ctx).Save(pos).Error; err != nil {
		return fmt.Errorf("positionRepository.Update: %w", err)
	}
	return nil
}

func (r *positionRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.Position{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("positionRepository.Delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrPositionNotFound
	}
	return nil
}
