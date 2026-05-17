package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/testhit/app/internal/domain"
	"github.com/testhit/app/internal/service"
)

func TestCreateEmployee_Success(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	now := time.Now()
	emp := &domain.Employee{
		ID:           1,
		DepartmentID: 1,
		FullName:     "Alice Smith",
		Position:     "Software Engineer",
		CreatedAt:    now,
	}

	req := domain.CreateEmployeeRequest{
		FullName: "Alice Smith",
		Position: "Software Engineer",
		HiredAt:  nil,
	}
	mockEmp.On("Create", 1, req).Return(emp, nil)

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{
		"full_name": "Alice Smith",
		"position":  "Software Engineer",
	})
	r := httptest.NewRequest(http.MethodPost, "/departments/1/employees/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.Employee
	json.NewDecoder(w.Body).Decode(&result)
	assert.Equal(t, "Alice Smith", result.FullName)
	assert.Equal(t, "Software Engineer", result.Position)
	assert.Equal(t, 1, result.DepartmentID)

	mockEmp.AssertExpectations(t)
}

func TestCreateEmployee_DepartmentNotFound(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	req := domain.CreateEmployeeRequest{
		FullName: "Bob Jones",
		Position: "Designer",
		HiredAt:  nil,
	}
	mockEmp.On("Create", 999, req).Return(nil, service.ErrNotFound)

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{
		"full_name": "Bob Jones",
		"position":  "Designer",
	})
	r := httptest.NewRequest(http.MethodPost, "/departments/999/employees/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
	mockEmp.AssertExpectations(t)
}

func TestCreateEmployee_EmptyFullName(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	req := domain.CreateEmployeeRequest{
		FullName: "",
		Position: "Engineer",
		HiredAt:  nil,
	}
	mockEmp.On("Create", 1, req).Return(nil, fmt.Errorf("%w: full_name is required", service.ErrValidation))

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{
		"full_name": "",
		"position":  "Engineer",
	})
	r := httptest.NewRequest(http.MethodPost, "/departments/1/employees/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockEmp.AssertExpectations(t)
}

func TestCreateEmployee_EmptyPosition(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	req := domain.CreateEmployeeRequest{
		FullName: "Carol White",
		Position: "",
		HiredAt:  nil,
	}
	mockEmp.On("Create", 1, req).Return(nil, fmt.Errorf("%w: position is required", service.ErrValidation))

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{
		"full_name": "Carol White",
		"position":  "",
	})
	r := httptest.NewRequest(http.MethodPost, "/departments/1/employees/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	mockEmp.AssertExpectations(t)
}

func TestCreateEmployee_WithHiredAt(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	hiredAt := time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC)
	now := time.Now()
	emp := &domain.Employee{
		ID:           2,
		DepartmentID: 1,
		FullName:     "Dave Brown",
		Position:     "Manager",
		HiredAt:      &hiredAt,
		CreatedAt:    now,
	}

	req := domain.CreateEmployeeRequest{
		FullName: "Dave Brown",
		Position: "Manager",
		HiredAt:  &hiredAt,
	}
	mockEmp.On("Create", 1, req).Return(emp, nil)

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{
		"full_name": "Dave Brown",
		"position":  "Manager",
		"hired_at":  hiredAt,
	})
	r := httptest.NewRequest(http.MethodPost, "/departments/1/employees/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result domain.Employee
	json.NewDecoder(w.Body).Decode(&result)
	assert.Equal(t, "Dave Brown", result.FullName)
	assert.NotNil(t, result.HiredAt)

	mockEmp.AssertExpectations(t)
}

func TestCreateEmployee_InvalidDeptID(t *testing.T) {
	mockDept := &MockDepartmentService{}
	mockEmp := &MockEmployeeService{}

	router := newTestRouter(mockDept, mockEmp)
	body, _ := json.Marshal(map[string]any{
		"full_name": "Eve Green",
		"position":  "Analyst",
	})
	r := httptest.NewRequest(http.MethodPost, "/departments/abc/employees/", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
