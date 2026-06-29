package entity

import (
	"time"

	"gorm.io/gorm"
)

// User merepresentasikan akun pengguna yang dapat login ke sistem.
type User struct {
	ID        string         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Username  string         `gorm:"uniqueIndex;not null"`
	Password  string         `gorm:"not null"`
	FullName  string         `gorm:"not null"`
	RoleID    string         `gorm:"type:uuid;not null"`
	IsActive  bool           `gorm:"default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`

	// Preload only — FK ke auth.roles dikelola via explicit SQL di migration
	Role Role `gorm:"foreignKey:RoleID"`
}

func (User) TableName() string { return "auth.users" }
