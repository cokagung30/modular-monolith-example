package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/cokagung30/modular-monolith-example/internal/hr/entity"
	"github.com/cokagung30/modular-monolith-example/internal/shared/pagination"
	"gorm.io/gorm"
)

var ErrWarningLetterNotFound = errors.New("surat peringatan tidak ditemukan")

type WarningLetterRepository interface {
	FindAll(ctx context.Context, employeeID string, params pagination.Params) ([]entity.WarningLetter, int64, error)
	FindByID(ctx context.Context, id string) (*entity.WarningLetter, error)
	Create(ctx context.Context, wl *entity.WarningLetter) error
	Update(ctx context.Context, wl *entity.WarningLetter) error
	Delete(ctx context.Context, id string) error
	ExistsByLetterNumber(ctx context.Context, letterNumber string) (bool, error)
}

type warningLetterRepository struct {
	db *gorm.DB
}

func NewWarningLetterRepository(db *gorm.DB) WarningLetterRepository {
	return &warningLetterRepository{db: db}
}

func (r *warningLetterRepository) FindAll(ctx context.Context, employeeID string, params pagination.Params) ([]entity.WarningLetter, int64, error) {
	var letters []entity.WarningLetter
	var total int64

	q := r.db.WithContext(ctx).Model(&entity.WarningLetter{}).Preload("Employee")
	if employeeID != "" {
		q = q.Where("employee_id = ?", employeeID)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("warningLetterRepository.FindAll: %w", err)
	}
	if err := q.Offset(params.Offset()).Limit(params.PerPage).Order("issued_at DESC").Find(&letters).Error; err != nil {
		return nil, 0, fmt.Errorf("warningLetterRepository.FindAll: %w", err)
	}

	return letters, total, nil
}

func (r *warningLetterRepository) FindByID(ctx context.Context, id string) (*entity.WarningLetter, error) {
	var wl entity.WarningLetter
	if err := r.db.WithContext(ctx).Preload("Employee").First(&wl, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWarningLetterNotFound
		}
		return nil, fmt.Errorf("warningLetterRepository.FindByID: %w", err)
	}
	return &wl, nil
}

func (r *warningLetterRepository) Create(ctx context.Context, wl *entity.WarningLetter) error {
	if err := r.db.WithContext(ctx).Create(wl).Error; err != nil {
		return fmt.Errorf("warningLetterRepository.Create: %w", err)
	}
	return nil
}

func (r *warningLetterRepository) Update(ctx context.Context, wl *entity.WarningLetter) error {
	wl.Employee = entity.Employee{}
	if err := r.db.WithContext(ctx).Save(wl).Error; err != nil {
		return fmt.Errorf("warningLetterRepository.Update: %w", err)
	}
	return nil
}

func (r *warningLetterRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.WarningLetter{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("warningLetterRepository.Delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrWarningLetterNotFound
	}
	return nil
}

func (r *warningLetterRepository) ExistsByLetterNumber(ctx context.Context, letterNumber string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entity.WarningLetter{}).Where("letter_number = ?", letterNumber).Count(&count).Error; err != nil {
		return false, fmt.Errorf("warningLetterRepository.ExistsByLetterNumber: %w", err)
	}
	return count > 0, nil
}
