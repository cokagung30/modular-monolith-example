package dto

import "time"

type CreatePositionRequest struct {
	Name         string `json:"name" validate:"required,min=2,max=100,no_special_char"`
	Description  string `json:"description" validate:"omitempty,max=500"`
	DepartmentID string `json:"department_id" validate:"required,uuid"`
}

type UpdatePositionRequest struct {
	Name         string `json:"name" validate:"omitempty,min=2,max=100,no_special_char"`
	Description  string `json:"description" validate:"omitempty,max=500"`
	DepartmentID string `json:"department_id" validate:"omitempty,uuid"`
}

type PositionResponse struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	DepartmentID   string    `json:"department_id"`
	DepartmentName string    `json:"department_name"`
	CreatedAt      time.Time `json:"created_at"`
}
