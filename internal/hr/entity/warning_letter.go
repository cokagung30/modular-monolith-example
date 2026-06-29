package entity

import "time"

type WarningLetter struct {
	ID           string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EmployeeID   string     `gorm:"type:uuid;not null;index"`
	Employee     Employee   `gorm:"foreignKey:EmployeeID"`
	LetterNumber string     `gorm:"not null;uniqueIndex"`
	Type         string     `gorm:"not null"`
	Reason       string     `gorm:"not null"`
	IssuedAt     time.Time  `gorm:"not null"`
	ExpiresAt    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (WarningLetter) TableName() string {
	return "hr.warning_letters"
}
