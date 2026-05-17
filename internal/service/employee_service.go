package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/testhit/app/internal/domain"
	"github.com/testhit/app/internal/repository"
	"gorm.io/gorm"
)

type EmployeeService interface {
	Create(deptID int, req domain.CreateEmployeeRequest) (*domain.Employee, error)
}

type employeeService struct {
	empRepo  repository.EmployeeRepository
	deptRepo repository.DepartmentRepository
}

func NewEmployeeService(empRepo repository.EmployeeRepository, deptRepo repository.DepartmentRepository) EmployeeService {
	return &employeeService{empRepo: empRepo, deptRepo: deptRepo}
}

func (s *employeeService) Create(deptID int, req domain.CreateEmployeeRequest) (*domain.Employee, error) {
	_, err := s.deptRepo.GetByID(deptID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		return nil, fmt.Errorf("%w: full_name is required", ErrValidation)
	}
	if len(fullName) > 200 {
		return nil, fmt.Errorf("%w: full_name must be 200 characters or fewer", ErrValidation)
	}

	position := strings.TrimSpace(req.Position)
	if position == "" {
		return nil, fmt.Errorf("%w: position is required", ErrValidation)
	}
	if len(position) > 200 {
		return nil, fmt.Errorf("%w: position must be 200 characters or fewer", ErrValidation)
	}

	emp := &domain.Employee{
		DepartmentID: deptID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      req.HiredAt,
	}
	if err := s.empRepo.Create(emp); err != nil {
		return nil, err
	}
	return emp, nil
}
