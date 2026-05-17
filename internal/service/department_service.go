package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/testhit/app/internal/domain"
	"github.com/testhit/app/internal/repository"
	"gorm.io/gorm"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrConflict       = errors.New("conflict")
	ErrValidation     = errors.New("validation error")
)

type DepartmentService interface {
	Create(req domain.CreateDepartmentRequest) (*domain.Department, error)
	GetTree(id int, depth int, includeEmployees bool) (*domain.DepartmentNode, error)
	Update(id int, req domain.UpdateDepartmentRequest) (*domain.Department, error)
	Delete(id int, req domain.DeleteDepartmentRequest) error
}

type departmentService struct {
	deptRepo repository.DepartmentRepository
	empRepo  repository.EmployeeRepository
}

func NewDepartmentService(deptRepo repository.DepartmentRepository, empRepo repository.EmployeeRepository) DepartmentService {
	return &departmentService{deptRepo: deptRepo, empRepo: empRepo}
}

func (s *departmentService) Create(req domain.CreateDepartmentRequest) (*domain.Department, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", ErrValidation)
	}
	if len(name) > 200 {
		return nil, fmt.Errorf("%w: name must be 200 characters or fewer", ErrValidation)
	}

	exists, err := s.deptRepo.ExistsByNameAndParent(name, req.ParentID, nil)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: department with this name already exists under the same parent", ErrConflict)
	}

	dept := &domain.Department{
		Name:     name,
		ParentID: req.ParentID,
	}
	if err := s.deptRepo.Create(dept); err != nil {
		return nil, err
	}
	return dept, nil
}

func (s *departmentService) GetTree(id int, depth int, includeEmployees bool) (*domain.DepartmentNode, error) {
	dept, err := s.deptRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	node := &domain.DepartmentNode{Department: *dept}

	if includeEmployees {
		employees, err := s.empRepo.GetByDepartmentID(id)
		if err != nil {
			return nil, err
		}
		node.Employees = employees
	}

	if depth > 1 {
		children, err := s.deptRepo.GetChildren(&id)
		if err != nil {
			return nil, err
		}
		for _, child := range children {
			childNode, err := s.GetTree(child.ID, depth-1, includeEmployees)
			if err != nil {
				return nil, err
			}
			node.Children = append(node.Children, *childNode)
		}
	}

	return node, nil
}

func (s *departmentService) Update(id int, req domain.UpdateDepartmentRequest) (*domain.Department, error) {
	dept, err := s.deptRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, fmt.Errorf("%w: name is required", ErrValidation)
		}
		if len(name) > 200 {
			return nil, fmt.Errorf("%w: name must be 200 characters or fewer", ErrValidation)
		}
		dept.Name = name
	}

	newParentID := dept.ParentID
	parentChanged := false

	if req.ClearParent {
		newParentID = nil
		parentChanged = true
	} else if req.ParentID != nil {
		newParentID = req.ParentID
		parentChanged = true
	}

	if parentChanged {
		if newParentID != nil && *newParentID == id {
			return nil, fmt.Errorf("%w: department cannot be its own parent", ErrConflict)
		}

		if newParentID != nil {
			descendants, err := s.deptRepo.GetDescendantIDs(id)
			if err != nil {
				return nil, err
			}
			for _, descID := range descendants {
				if descID == *newParentID {
					return nil, fmt.Errorf("%w: cannot move department into its own subtree", ErrConflict)
				}
			}
		}

		nameToCheck := dept.Name
		existsID := id
		exists, err := s.deptRepo.ExistsByNameAndParent(nameToCheck, newParentID, &existsID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("%w: department with this name already exists under the target parent", ErrConflict)
		}

		dept.ParentID = newParentID
	} else if req.Name != nil {
		exists, err := s.deptRepo.ExistsByNameAndParent(dept.Name, dept.ParentID, &id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("%w: department with this name already exists under the same parent", ErrConflict)
		}
	}

	if err := s.deptRepo.Update(dept); err != nil {
		return nil, err
	}
	return dept, nil
}

func (s *departmentService) Delete(id int, req domain.DeleteDepartmentRequest) error {
	_, err := s.deptRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		return err
	}

	switch req.Mode {
	case "cascade":
		return s.deptRepo.Delete(id)
	case "reassign":
		if req.ReassignToDepartmentID == nil {
			return fmt.Errorf("%w: reassign_to_department_id is required for reassign mode", ErrValidation)
		}
		_, err := s.deptRepo.GetByID(*req.ReassignToDepartmentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("%w: reassign target department not found", ErrNotFound)
			}
			return err
		}

		dept, err := s.deptRepo.GetByID(id)
		if err != nil {
			return err
		}

		if err := s.deptRepo.ReassignEmployees(id, *req.ReassignToDepartmentID); err != nil {
			return err
		}

		if err := s.deptRepo.ReassignChildren(id, dept.ParentID); err != nil {
			return err
		}

		return s.deptRepo.Delete(id)
	default:
		return fmt.Errorf("%w: mode must be 'cascade' or 'reassign'", ErrValidation)
	}
}
