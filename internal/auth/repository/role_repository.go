package repository

import (
	"context"
	"errors"

	"github.com/cokagung30/modular-monolith-example/internal/auth/entity"
	"gorm.io/gorm"
)

var ErrRoleNotFound = errors.New("role tidak ditemukan")

// RoleRepository mendefinisikan operasi database untuk entity Role.
type RoleRepository interface {
	FindBySlug(ctx context.Context, slug string) (*entity.Role, error)
	FindAll(ctx context.Context) ([]entity.Role, error)
	Create(ctx context.Context, role *entity.Role) error
	CreateModuleAccess(ctx context.Context, access *entity.RoleModuleAccess) error
	ExistsBySlug(ctx context.Context, slug string) (bool, error)
}

type roleRepository struct {
	db *gorm.DB
}

// NewRoleRepository membuat instance baru RoleRepository.
func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) FindBySlug(ctx context.Context, slug string) (*entity.Role, error) {
	var role entity.Role
	err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRoleNotFound
	}
	return &role, err
}

func (r *roleRepository) FindAll(ctx context.Context) ([]entity.Role, error) {
	var roles []entity.Role
	err := r.db.WithContext(ctx).Find(&roles).Error
	return roles, err
}

func (r *roleRepository) Create(ctx context.Context, role *entity.Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *roleRepository) CreateModuleAccess(ctx context.Context, access *entity.RoleModuleAccess) error {
	return r.db.WithContext(ctx).Create(access).Error
}

func (r *roleRepository) ExistsBySlug(ctx context.Context, slug string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Role{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}
