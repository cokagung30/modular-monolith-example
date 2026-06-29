package entity

import (
	"time"

	"gorm.io/gorm"
)

type Employee struct {
	ID           string         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	NIK          string         `gorm:"not null;uniqueIndex"`
	FullName     string         `gorm:"not null"`
	Email        string         `gorm:"not null;uniqueIndex"`
	Phone        string         `gorm:"not null"`
	BirthDate    time.Time      `gorm:"not null"`
	Address      string         `gorm:"not null"`
	DepartmentID string         `gorm:"type:uuid;not null;index"`
	Department   Department     `gorm:"foreignKey:DepartmentID"`
	PositionID   string         `gorm:"type:uuid;not null;index"`
	Position     Position       `gorm:"foreignKey:PositionID"`
	JoinDate     time.Time      `gorm:"not null"`
	IsActive     bool           `gorm:"not null;default:true"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

func (Employee) TableName() string {
	return "hr.employees"
}
