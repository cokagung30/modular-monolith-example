package dto

import "time"

type CreateDepartmentRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=100,no_special_char"`
	Description string `json:"description" validate:"omitempty,max=500"`
}

type UpdateDepartmentRequest struct {
	Name        string `json:"name" validate:"omitempty,min=2,max=100,no_special_char"`
	Description string `json:"description" validate:"omitempty,max=500"`
}

type DepartmentResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
