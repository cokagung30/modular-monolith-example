package dto

import "time"

type CreateProjectRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=200,no_special_char"`
	Description string `json:"description" validate:"omitempty,max=1000"`
	StartDate   string `json:"start_date" validate:"required,date_only"`
	EndDate     string `json:"end_date" validate:"omitempty,date_only"`
	Status      string `json:"status" validate:"required,oneof=active completed cancelled"`
}

type UpdateProjectRequest struct {
	Name        string `json:"name" validate:"omitempty,min=2,max=200,no_special_char"`
	Description string `json:"description" validate:"omitempty,max=1000"`
	StartDate   string `json:"start_date" validate:"omitempty,date_only"`
	EndDate     string `json:"end_date" validate:"omitempty,date_only"`
	Status      string `json:"status" validate:"omitempty,oneof=active completed cancelled"`
}

type ProjectResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	StartDate   string     `json:"start_date"`
	EndDate     *string    `json:"end_date"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
}
