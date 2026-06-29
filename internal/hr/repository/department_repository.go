package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/cokagung30/modular-monolith-example/internal/hr/entity"
	"github.com/cokagung30/modular-monolith-example/internal/shared/pagination"
	"gorm.io/gorm"
)

var ErrDepartmentNotFound = errors.New("departemen tidak ditemukan")

type DepartmentRepository interface {
	FindAll(ctx context.Context, params pagination.Params) ([]entity.Department, int64, error)
	FindByID(ctx context.Context, id string) (*entity.Department, error)
	Create(ctx context.Context, dept *entity.Department) error
	Update(ctx context.Context, dept *entity.Department) error
	Delete(ctx context.Context, id string) error
	ExistsByName(ctx context.Context, name string) (bool, error)
}

type departmentRepository struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepository{db: db}
}

func (r *departmentRepository) FindAll(ctx context.Context, params pagination.Params) ([]entity.Department, int64, error) {
	var depts []entity.Department
	var total int64

	q := r.db.WithContext(ctx).Model(&entity.Department{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("departmentRepository.FindAll: %w", err)
	}
	if err := q.Offset(params.Offset()).Limit(params.PerPage).Order("name ASC").Find(&depts).Error; err != nil {
		return nil, 0, fmt.Errorf("departmentRepository.FindAll: %w", err)
	}

	return depts, total, nil
}

func (r *departmentRepository) FindByID(ctx context.Context, id string) (*entity.Department, error) {
	var dept entity.Department
	if err := r.db.WithContext(ctx).First(&dept, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDepartmentNotFound
		}
		return nil, fmt.Errorf("departmentRepository.FindByID: %w", err)
	}
	return &dept, nil
}

func (r *departmentRepository) Create(ctx context.Context, dept *entity.Department) error {
	if err := r.db.WithContext(ctx).Create(dept).Error; err != nil {
		return fmt.Errorf("departmentRepository.Create: %w", err)
	}
	return nil
}

func (r *departmentRepository) Update(ctx context.Context, dept *entity.Department) error {
	if err := r.db.WithContext(ctx).Save(dept).Error; err != nil {
		return fmt.Errorf("departmentRepository.Update: %w", err)
	}
	return nil
}

func (r *departmentRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.Department{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("departmentRepository.Delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrDepartmentNotFound
	}
	return nil
}

func (r *departmentRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entity.Department{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return false, fmt.Errorf("departmentRepository.ExistsByName: %w", err)
	}
	return count > 0, nil
}
