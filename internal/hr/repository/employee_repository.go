package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	pkg_cache "github.com/cokagung30/modular-monolith-example/pkg/cache"
	"github.com/cokagung30/modular-monolith-example/internal/hr/entity"
	"github.com/cokagung30/modular-monolith-example/internal/shared/pagination"
	"gorm.io/gorm"
)

var ErrEmployeeNotFound = errors.New("karyawan tidak ditemukan")

const (
	employeeCacheByID   = "hr-system:hr:employee:%s"
	employeeCacheList   = "hr-system:hr:employees:%d:%d"
	employeeCacheListPat = "hr-system:hr:employees:*"
	ttlEmployeeByID     = 30 * time.Minute
	ttlEmployeeList     = 5 * time.Minute
)

type EmployeeRepository interface {
	FindAll(ctx context.Context, params pagination.Params) ([]entity.Employee, int64, error)
	FindByID(ctx context.Context, id string) (*entity.Employee, error)
	FindByNIK(ctx context.Context, nik string) (*entity.Employee, error)
	Create(ctx context.Context, emp *entity.Employee) error
	Update(ctx context.Context, emp *entity.Employee) error
	Delete(ctx context.Context, id string) error
	ExistsByNIK(ctx context.Context, nik string) (bool, error)
}

type employeeRepository struct {
	db    *gorm.DB
	cache pkg_cache.Cache
}

func NewEmployeeRepository(db *gorm.DB, cache pkg_cache.Cache) EmployeeRepository {
	return &employeeRepository{db: db, cache: cache}
}

func (r *employeeRepository) FindAll(ctx context.Context, params pagination.Params) ([]entity.Employee, int64, error) {
	key := fmt.Sprintf(employeeCacheList, params.Page, params.PerPage)

	if cached, err := r.cache.Get(ctx, key); err == nil {
		type listResult struct {
			Items []entity.Employee
			Total int64
		}
		var result listResult
		if err := json.Unmarshal([]byte(cached), &result); err == nil {
			return result.Items, result.Total, nil
		}
	}

	var employees []entity.Employee
	var total int64

	q := r.db.WithContext(ctx).Model(&entity.Employee{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("employeeRepository.FindAll: %w", err)
	}
	if err := q.Preload("Department").Preload("Position").
		Offset(params.Offset()).Limit(params.PerPage).
		Order("full_name ASC").Find(&employees).Error; err != nil {
		return nil, 0, fmt.Errorf("employeeRepository.FindAll: %w", err)
	}

	type listResult struct {
		Items []entity.Employee
		Total int64
	}
	if data, err := json.Marshal(listResult{Items: employees, Total: total}); err == nil {
		_ = r.cache.Set(ctx, key, string(data), ttlEmployeeList)
	}

	return employees, total, nil
}

func (r *employeeRepository) FindByID(ctx context.Context, id string) (*entity.Employee, error) {
	key := fmt.Sprintf(employeeCacheByID, id)

	if cached, err := r.cache.Get(ctx, key); err == nil {
		var emp entity.Employee
		if err := json.Unmarshal([]byte(cached), &emp); err == nil {
			return &emp, nil
		}
	}

	var emp entity.Employee
	if err := r.db.WithContext(ctx).Preload("Department").Preload("Position").
		First(&emp, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEmployeeNotFound
		}
		return nil, fmt.Errorf("employeeRepository.FindByID: %w", err)
	}

	if data, err := json.Marshal(emp); err == nil {
		_ = r.cache.Set(ctx, key, string(data), ttlEmployeeByID)
	}

	return &emp, nil
}

func (r *employeeRepository) FindByNIK(ctx context.Context, nik string) (*entity.Employee, error) {
	var emp entity.Employee
	if err := r.db.WithContext(ctx).Preload("Department").Preload("Position").
		First(&emp, "nik = ?", nik).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEmployeeNotFound
		}
		return nil, fmt.Errorf("employeeRepository.FindByNIK: %w", err)
	}
	return &emp, nil
}

func (r *employeeRepository) Create(ctx context.Context, emp *entity.Employee) error {
	if err := r.db.WithContext(ctx).Create(emp).Error; err != nil {
		return fmt.Errorf("employeeRepository.Create: %w", err)
	}
	r.invalidateListCache(ctx)
	return nil
}

func (r *employeeRepository) Update(ctx context.Context, emp *entity.Employee) error {
	emp.Department = entity.Department{}
	emp.Position = entity.Position{}
	if err := r.db.WithContext(ctx).Save(emp).Error; err != nil {
		return fmt.Errorf("employeeRepository.Update: %w", err)
	}
	r.invalidateCache(ctx, emp.ID)
	return nil
}

func (r *employeeRepository) Delete(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.Employee{}, "id = ?", id)
	if result.Error != nil {
		return fmt.Errorf("employeeRepository.Delete: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrEmployeeNotFound
	}
	r.invalidateCache(ctx, id)
	return nil
}

func (r *employeeRepository) ExistsByNIK(ctx context.Context, nik string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&entity.Employee{}).Where("nik = ?", nik).Count(&count).Error; err != nil {
		return false, fmt.Errorf("employeeRepository.ExistsByNIK: %w", err)
	}
	return count > 0, nil
}

func (r *employeeRepository) invalidateCache(ctx context.Context, id string) {
	_ = r.cache.Del(ctx, fmt.Sprintf(employeeCacheByID, id))
	r.invalidateListCache(ctx)
}

func (r *employeeRepository) invalidateListCache(ctx context.Context) {
	if keys, err := r.cache.Keys(ctx, employeeCacheListPat); err == nil && len(keys) > 0 {
		_ = r.cache.Del(ctx, keys...)
	}
}
