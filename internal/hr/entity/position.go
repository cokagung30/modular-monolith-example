package entity

import "time"

type Position struct {
	ID           string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name         string     `gorm:"not null"`
	Description  string
	DepartmentID string     `gorm:"type:uuid;not null;index"`
	Department   Department `gorm:"foreignKey:DepartmentID"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Position) TableName() string {
	return "hr.positions"
}
