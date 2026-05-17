package repository

import (
	"github.com/testhit/app/internal/domain"
	"gorm.io/gorm"
)

type EmployeeRepository interface {
	Create(emp *domain.Employee) error
	GetByDepartmentID(deptID int) ([]domain.Employee, error)
}

type employeeRepo struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepo{db: db}
}

func (r *employeeRepo) Create(emp *domain.Employee) error {
	return r.db.Create(emp).Error
}

func (r *employeeRepo) GetByDepartmentID(deptID int) ([]domain.Employee, error) {
	var employees []domain.Employee
	err := r.db.Where("department_id = ?", deptID).
		Order("created_at ASC, full_name ASC").
		Find(&employees).Error
	return employees, err
}
