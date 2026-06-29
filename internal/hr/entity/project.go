package entity

import "time"

type Project struct {
	ID          string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string     `gorm:"not null"`
	Description string
	StartDate   time.Time  `gorm:"not null"`
	EndDate     *time.Time
	Status      string     `gorm:"not null;default:'active'"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Project) TableName() string {
	return "hr.projects"
}
