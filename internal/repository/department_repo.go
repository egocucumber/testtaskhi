package repository

import (
	"github.com/testhit/app/internal/domain"
	"gorm.io/gorm"
)

type DepartmentRepository interface {
	Create(dept *domain.Department) error
	GetByID(id int) (*domain.Department, error)
	GetChildren(parentID *int) ([]domain.Department, error)
	GetDescendantIDs(id int) ([]int, error)
	ExistsByNameAndParent(name string, parentID *int, excludeID *int) (bool, error)
	Update(dept *domain.Department) error
	Delete(id int) error
	ReassignChildren(oldParentID int, newParentID *int) error
	ReassignEmployees(fromDeptID int, toDeptID int) error
}

type departmentRepo struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepo{db: db}
}

func (r *departmentRepo) Create(dept *domain.Department) error {
	return r.db.Create(dept).Error
}

func (r *departmentRepo) GetByID(id int) (*domain.Department, error) {
	var dept domain.Department
	err := r.db.First(&dept, id).Error
	if err != nil {
		return nil, err
	}
	return &dept, nil
}

func (r *departmentRepo) GetChildren(parentID *int) ([]domain.Department, error) {
	var depts []domain.Department
	query := r.db.Model(&domain.Department{})
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	err := query.Find(&depts).Error
	return depts, err
}

func (r *departmentRepo) GetDescendantIDs(id int) ([]int, error) {
	var ids []int
	err := r.db.Raw(`
		WITH RECURSIVE subtree AS (
			SELECT id FROM departments WHERE id = ?
			UNION ALL
			SELECT d.id FROM departments d
			JOIN subtree s ON d.parent_id = s.id
		)
		SELECT id FROM subtree WHERE id != ?
	`, id, id).Scan(&ids).Error
	return ids, err
}

func (r *departmentRepo) ExistsByNameAndParent(name string, parentID *int, excludeID *int) (bool, error) {
	query := r.db.Model(&domain.Department{}).Where("name = ?", name)
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	if excludeID != nil {
		query = query.Where("id != ?", *excludeID)
	}
	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

func (r *departmentRepo) Update(dept *domain.Department) error {
	return r.db.Save(dept).Error
}

func (r *departmentRepo) Delete(id int) error {
	return r.db.Delete(&domain.Department{}, id).Error
}

func (r *departmentRepo) ReassignChildren(oldParentID int, newParentID *int) error {
	return r.db.Model(&domain.Department{}).
		Where("parent_id = ?", oldParentID).
		Update("parent_id", newParentID).Error
}

func (r *departmentRepo) ReassignEmployees(fromDeptID int, toDeptID int) error {
	return r.db.Model(&domain.Employee{}).
		Where("department_id = ?", fromDeptID).
		Update("department_id", toDeptID).Error
}
