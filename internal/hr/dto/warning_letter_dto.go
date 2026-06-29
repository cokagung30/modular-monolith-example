package dto

import "time"

type CreateWarningLetterRequest struct {
	EmployeeID   string `json:"employee_id" validate:"required,uuid"`
	LetterNumber string `json:"letter_number" validate:"required,min=3,max=50"`
	Type         string `json:"type" validate:"required,oneof=SP1 SP2 SP3"`
	Reason       string `json:"reason" validate:"required,min=10,max=1000"`
	IssuedAt     string `json:"issued_at" validate:"required,date_only"`
	ExpiresAt    string `json:"expires_at" validate:"omitempty,date_only"`
}

type UpdateWarningLetterRequest struct {
	LetterNumber string `json:"letter_number" validate:"omitempty,min=3,max=50"`
	Type         string `json:"type" validate:"omitempty,oneof=SP1 SP2 SP3"`
	Reason       string `json:"reason" validate:"omitempty,min=10,max=1000"`
	IssuedAt     string `json:"issued_at" validate:"omitempty,date_only"`
	ExpiresAt    string `json:"expires_at" validate:"omitempty,date_only"`
}

type WarningLetterResponse struct {
	ID           string     `json:"id"`
	EmployeeID   string     `json:"employee_id"`
	EmployeeName string     `json:"employee_name"`
	LetterNumber string     `json:"letter_number"`
	Type         string     `json:"type"`
	Reason       string     `json:"reason"`
	IssuedAt     string     `json:"issued_at"`
	ExpiresAt    *string    `json:"expires_at"`
	CreatedAt    time.Time  `json:"created_at"`
}
