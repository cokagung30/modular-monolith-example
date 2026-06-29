package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cokagung30/modular-monolith-example/internal/contract"
	"github.com/cokagung30/modular-monolith-example/internal/hr/dto"
	"github.com/cokagung30/modular-monolith-example/internal/hr/entity"
	"github.com/cokagung30/modular-monolith-example/internal/hr/repository"
	"github.com/cokagung30/modular-monolith-example/internal/shared/pagination"
)

var (
	ErrEmployeeNotFound = errors.New("karyawan tidak ditemukan")
	ErrNIKExists        = errors.New("NIK sudah terdaftar")
)

// EmployeeService menggabungkan operasi CRUD dan contract.EmployeeProvider.
type EmployeeService interface {
	GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[dto.EmployeeResponse], error)
	GetByID(ctx context.Context, id string) (*dto.EmployeeResponse, error)
	Create(ctx context.Context, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error)
	Update(ctx context.Context, id string, req dto.UpdateEmployeeRequest) (*dto.EmployeeResponse, error)
	Delete(ctx context.Context, id string) error
	contract.EmployeeProvider
}

type employeeServiceImpl struct {
	repo repository.EmployeeRepository
}

func NewEmployeeService(repo repository.EmployeeRepository) EmployeeService {
	return &employeeServiceImpl{repo: repo}
}

func (s *employeeServiceImpl) GetAll(ctx context.Context, params pagination.Params) (*pagination.Result[dto.EmployeeResponse], error) {
	employees, total, err := s.repo.FindAll(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("employeeService.GetAll: %w", err)
	}

	items := make([]dto.EmployeeResponse, len(employees))
	for i, e := range employees {
		items[i] = toEmployeeResponse(&e)
	}

	return &pagination.Result[dto.EmployeeResponse]{
		Data: items,
		Meta: pagination.BuildMeta(params, total),
	}, nil
}

func (s *employeeServiceImpl) GetByID(ctx context.Context, id string) (*dto.EmployeeResponse, error) {
	emp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			return nil, ErrEmployeeNotFound
		}
		return nil, fmt.Errorf("employeeService.GetByID: %w", err)
	}
	resp := toEmployeeResponse(emp)
	return &resp, nil
}

func (s *employeeServiceImpl) Create(ctx context.Context, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error) {
	exists, err := s.repo.ExistsByNIK(ctx, req.NIK)
	if err != nil {
		return nil, fmt.Errorf("employeeService.Create: %w", err)
	}
	if exists {
		return nil, ErrNIKExists
	}

	birthDate, _ := time.Parse("2006-01-02", req.BirthDate)
	joinDate, _ := time.Parse("2006-01-02", req.JoinDate)

	emp := &entity.Employee{
		NIK:          req.NIK,
		FullName:     req.FullName,
		Email:        req.Email,
		Phone:        req.Phone,
		BirthDate:    birthDate,
		Address:      req.Address,
		DepartmentID: req.DepartmentID,
		PositionID:   req.PositionID,
		JoinDate:     joinDate,
		IsActive:     true,
	}

	if err := s.repo.Create(ctx, emp); err != nil {
		return nil, fmt.Errorf("employeeService.Create: %w", err)
	}

	created, err := s.repo.FindByID(ctx, emp.ID)
	if err != nil {
		return nil, fmt.Errorf("employeeService.Create: %w", err)
	}

	resp := toEmployeeResponse(created)
	return &resp, nil
}

func (s *employeeServiceImpl) Update(ctx context.Context, id string, req dto.UpdateEmployeeRequest) (*dto.EmployeeResponse, error) {
	emp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			return nil, ErrEmployeeNotFound
		}
		return nil, fmt.Errorf("employeeService.Update: %w", err)
	}

	if req.FullName != "" {
		emp.FullName = req.FullName
	}
	if req.Email != "" {
		emp.Email = req.Email
	}
	if req.Phone != "" {
		emp.Phone = req.Phone
	}
	if req.BirthDate != "" {
		t, _ := time.Parse("2006-01-02", req.BirthDate)
		emp.BirthDate = t
	}
	if req.Address != "" {
		emp.Address = req.Address
	}
	if req.DepartmentID != "" {
		emp.DepartmentID = req.DepartmentID
	}
	if req.PositionID != "" {
		emp.PositionID = req.PositionID
	}
	if req.IsActive != nil {
		emp.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, emp); err != nil {
		return nil, fmt.Errorf("employeeService.Update: %w", err)
	}

	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("employeeService.Update: %w", err)
	}

	resp := toEmployeeResponse(updated)
	return &resp, nil
}

func (s *employeeServiceImpl) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			return ErrEmployeeNotFound
		}
		return fmt.Errorf("employeeService.Delete: %w", err)
	}
	return nil
}

// GetEmployeeByID mengimplementasikan contract.EmployeeProvider.
func (s *employeeServiceImpl) GetEmployeeByID(ctx context.Context, id string) (*contract.EmployeeData, error) {
	emp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			return nil, ErrEmployeeNotFound
		}
		return nil, fmt.Errorf("employeeService.GetEmployeeByID: %w", err)
	}
	return toContractData(emp), nil
}

// GetEmployeeByNIK mengimplementasikan contract.EmployeeProvider.
func (s *employeeServiceImpl) GetEmployeeByNIK(ctx context.Context, nik string) (*contract.EmployeeData, error) {
	emp, err := s.repo.FindByNIK(ctx, nik)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			return nil, ErrEmployeeNotFound
		}
		return nil, fmt.Errorf("employeeService.GetEmployeeByNIK: %w", err)
	}
	return toContractData(emp), nil
}

// IsEmployeeActive mengimplementasikan contract.EmployeeProvider.
func (s *employeeServiceImpl) IsEmployeeActive(ctx context.Context, id string) (bool, error) {
	emp, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			return false, ErrEmployeeNotFound
		}
		return false, fmt.Errorf("employeeService.IsEmployeeActive: %w", err)
	}
	return emp.IsActive, nil
}

func toEmployeeResponse(e *entity.Employee) dto.EmployeeResponse {
	return dto.EmployeeResponse{
		ID:             e.ID,
		NIK:            e.NIK,
		FullName:       e.FullName,
		Email:          e.Email,
		Phone:          e.Phone,
		BirthDate:      e.BirthDate.Format("2006-01-02"),
		Address:        e.Address,
		DepartmentID:   e.DepartmentID,
		DepartmentName: e.Department.Name,
		PositionID:     e.PositionID,
		PositionName:   e.Position.Name,
		JoinDate:       e.JoinDate.Format("2006-01-02"),
		IsActive:       e.IsActive,
		CreatedAt:      e.CreatedAt,
	}
}

func toContractData(e *entity.Employee) *contract.EmployeeData {
	return &contract.EmployeeData{
		ID:           e.ID,
		NIK:          e.NIK,
		FullName:     e.FullName,
		DepartmentID: e.DepartmentID,
		PositionID:   e.PositionID,
		JoinDate:     e.JoinDate.Format("2006-01-02"),
		IsActive:     e.IsActive,
	}
}
