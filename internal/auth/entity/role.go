package entity

import "time"

// Role merepresentasikan role/jabatan akses dalam sistem RBAC.
type Role struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string    `gorm:"not null"`
	Slug        string    `gorm:"uniqueIndex;not null"`
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Role) TableName() string { return "auth.roles" }

// RoleModuleAccess mendefinisikan hak akses sebuah role terhadap module tertentu.
type RoleModuleAccess struct {
	ID         string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	RoleID     string    `gorm:"type:uuid;not null;index"`
	ModuleName string    `gorm:"not null"`
	CanRead    bool      `gorm:"default:false"`
	CanWrite   bool      `gorm:"default:false"`
	CanDelete  bool      `gorm:"default:false"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (RoleModuleAccess) TableName() string { return "auth.role_module_access" }
