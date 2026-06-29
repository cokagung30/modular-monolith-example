package dto

import "time"

type CreateEmployeeRequest struct {
	NIK          string `json:"nik" validate:"required,nik"`
	FullName     string `json:"full_name" validate:"required,min=3,max=100,no_special_char"`
	Email        string `json:"email" validate:"required,email"`
	Phone        string `json:"phone" validate:"required,phone_id"`
	BirthDate    string `json:"birth_date" validate:"required,date_only"`
	Address      string `json:"address" validate:"required,max=500"`
	DepartmentID string `json:"department_id" validate:"required,uuid"`
	PositionID   string `json:"position_id" validate:"required,uuid"`
	JoinDate     string `json:"join_date" validate:"required,date_only"`
}

type UpdateEmployeeRequest struct {
	FullName     string `json:"full_name" validate:"omitempty,min=3,max=100,no_special_char"`
	Email        string `json:"email" validate:"omitempty,email"`
	Phone        string `json:"phone" validate:"omitempty,phone_id"`
	BirthDate    string `json:"birth_date" validate:"omitempty,date_only"`
	Address      string `json:"address" validate:"omitempty,max=500"`
	DepartmentID string `json:"department_id" validate:"omitempty,uuid"`
	PositionID   string `json:"position_id" validate:"omitempty,uuid"`
	IsActive     *bool  `json:"is_active" validate:"omitempty"`
}

type EmployeeResponse struct {
	ID             string    `json:"id"`
	NIK            string    `json:"nik"`
	FullName       string    `json:"full_name"`
	Email          string    `json:"email"`
	Phone          string    `json:"phone"`
	BirthDate      string    `json:"birth_date"`
	Address        string    `json:"address"`
	DepartmentID   string    `json:"department_id"`
	DepartmentName string    `json:"department_name"`
	PositionID     string    `json:"position_id"`
	PositionName   string    `json:"position_name"`
	JoinDate       string    `json:"join_date"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}
