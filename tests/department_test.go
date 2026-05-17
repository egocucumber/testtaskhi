package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/testhit/app/internal/domain"
	"github.com/testhit/app/internal/handler"
	"github.com/testhit/app/internal/service"
)

type MockDepartmentService struct {
	mock.Mock
}

func (m *MockDepartmentService) Create(req domain.CreateDepartmentRequest) (*domain.Department, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Department), args.Error(1)
}

func (m *MockDepartmentService) GetTree(id int, depth int, includeEmployees bool) (*domain.DepartmentNode, error) {
	args := m.Called(id, depth, includeEmployees)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.DepartmentNode), args.Error(1)
}

func (m *MockDepartmentService) Update(id int, req domain.UpdateDepartmentRequest) (*domain.Department, error) {
	args := m.Called(id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Department), args.Error(1)
}

func (m *MockDepartmentService) Delete(id int, req domain.DeleteDepartmentRequest) error {
	args := m.Called(id, req)
	return args.Error(0)
}

type MockEmployeeService struct {
	mock.Mock
}

func (m *MockEmployeeService) Create(deptID int, req domain.CreateEmployeeRequest) (*domain.Employee, error) {
	args := m.Called(deptID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Employee), args.Error(1)
}

func newTestRouter(deptSvc service.DepartmentService, empSvc service.EmployeeService) http.Handler {
	return handler.NewRouter(deptSvc, empSvc)
}

func TestCreateDepartment_Success(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	now := time.Now()
	dept := &domain.Department{ID: 1, Name: "Engineering", ParentID: nil, CreatedAt: now}

	req := domain.CreateDepartmentRequest{Name: "Engineering", ParentID: nil}
	mockDept.On("Create", req).Return(dept, nil)

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{"name": "Engineering"})
	r := httptest.NewRequest(http.MethodPost, "/departments/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.Department
	json.NewDecoder(w.Body).Decode(&result)
	assert.Equal(t, "Engineering", result.Name)
	assert.Equal(t, 1, result.ID)

	mockDept.AssertExpectations(t)
}

func TestCreateDepartment_EmptyName(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	req := domain.CreateDepartmentRequest{Name: "", ParentID: nil}
	mockDept.On("Create", req).Return(nil, service.ErrValidation)

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{"name": ""})
	r := httptest.NewRequest(http.MethodPost, "/departments/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateDepartment_DuplicateName(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	req := domain.CreateDepartmentRequest{Name: "Engineering", ParentID: nil}
	mockDept.On("Create", req).Return(nil, service.ErrConflict)

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{"name": "Engineering"})
	r := httptest.NewRequest(http.MethodPost, "/departments/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestGetDepartment_Success(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	now := time.Now()
	node := &domain.DepartmentNode{
		Department: domain.Department{ID: 1, Name: "Engineering", CreatedAt: now},
		Employees: []domain.Employee{
			{ID: 1, DepartmentID: 1, FullName: "Alice Smith", Position: "Engineer", CreatedAt: now},
		},
		Children: []domain.DepartmentNode{},
	}

	mockDept.On("GetTree", 1, 1, true).Return(node, nil)

	router := newTestRouter(mockDept, mockEmp)
	r := httptest.NewRequest(http.MethodGet, "/departments/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.DepartmentNode
	json.NewDecoder(w.Body).Decode(&result)
	assert.Equal(t, "Engineering", result.Name)
	assert.Len(t, result.Employees, 1)
	assert.Equal(t, "Alice Smith", result.Employees[0].FullName)

	mockDept.AssertExpectations(t)
}

func TestGetDepartment_WithDepth(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	now := time.Now()
	childNode := domain.DepartmentNode{
		Department: domain.Department{ID: 2, Name: "Backend", ParentID: intPtr(1), CreatedAt: now},
	}
	node := &domain.DepartmentNode{
		Department: domain.Department{ID: 1, Name: "Engineering", CreatedAt: now},
		Children:   []domain.DepartmentNode{childNode},
	}

	mockDept.On("GetTree", 1, 3, true).Return(node, nil)

	router := newTestRouter(mockDept, mockEmp)
	r := httptest.NewRequest(http.MethodGet, "/departments/1?depth=3", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.DepartmentNode
	json.NewDecoder(w.Body).Decode(&result)
	assert.Len(t, result.Children, 1)
	assert.Equal(t, "Backend", result.Children[0].Name)

	mockDept.AssertExpectations(t)
}

func TestGetDepartment_NotFound(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	mockDept.On("GetTree", 999, 1, true).Return(nil, service.ErrNotFound)

	router := newTestRouter(mockDept, mockEmp)
	r := httptest.NewRequest(http.MethodGet, "/departments/999", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
	mockDept.AssertExpectations(t)
}

func TestUpdateDepartment_CycleDetection(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	parentID := 2
	req := domain.UpdateDepartmentRequest{ParentID: &parentID}
	mockDept.On("Update", 1, req).Return(nil, service.ErrConflict)

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{"parent_id": 2})
	r := httptest.NewRequest(http.MethodPatch, "/departments/1", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusConflict, w.Code)
	mockDept.AssertExpectations(t)
}

func TestUpdateDepartment_SelfParent(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	parentID := 1
	req := domain.UpdateDepartmentRequest{ParentID: &parentID}
	mockDept.On("Update", 1, req).Return(nil, service.ErrConflict)

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{"parent_id": 1})
	r := httptest.NewRequest(http.MethodPatch, "/departments/1", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusConflict, w.Code)
	mockDept.AssertExpectations(t)
}

func TestUpdateDepartment_Success(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	name := "Updated Engineering"
	req := domain.UpdateDepartmentRequest{Name: &name}
	dept := &domain.Department{ID: 1, Name: "Updated Engineering"}
	mockDept.On("Update", 1, req).Return(dept, nil)

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{"name": "Updated Engineering"})
	r := httptest.NewRequest(http.MethodPatch, "/departments/1", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	var result domain.Department
	json.NewDecoder(w.Body).Decode(&result)
	assert.Equal(t, "Updated Engineering", result.Name)

	mockDept.AssertExpectations(t)
}

func TestDeleteDepartment_Cascade(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	req := domain.DeleteDepartmentRequest{Mode: "cascade"}
	mockDept.On("Delete", 1, req).Return(nil)

	router := newTestRouter(mockDept, mockEmp)
	r := httptest.NewRequest(http.MethodDelete, "/departments/1?mode=cascade", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusNoContent, w.Code)
	mockDept.AssertExpectations(t)
}

func TestDeleteDepartment_Reassign(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	reassignTo := 2
	req := domain.DeleteDepartmentRequest{Mode: "reassign", ReassignToDepartmentID: &reassignTo}
	mockDept.On("Delete", 1, req).Return(nil)

	router := newTestRouter(mockDept, mockEmp)
	r := httptest.NewRequest(http.MethodDelete, "/departments/1?mode=reassign&reassign_to_department_id=2", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusNoContent, w.Code)
	mockDept.AssertExpectations(t)
}

func TestDeleteDepartment_NotFound(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	req := domain.DeleteDepartmentRequest{Mode: "cascade"}
	mockDept.On("Delete", 999, req).Return(service.ErrNotFound)

	router := newTestRouter(mockDept, mockEmp)
	r := httptest.NewRequest(http.MethodDelete, "/departments/999?mode=cascade", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
	mockDept.AssertExpectations(t)
}

func intPtr(i int) *int {
	return &i
}
