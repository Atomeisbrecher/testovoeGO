package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testovoe/internal/employee/mocks"
	"testovoe/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateDepartmentHandler(t *testing.T) {
	mockUC := new(mocks.MockUseCase)
	h := &Handlers{uc: mockUC}

	reqBody, _ := json.Marshal(map[string]interface{}{
		"name":      "IT Department",
		"parent_id": nil,
	})

	mockUC.On("CreateDepartment", "IT Department", (*uint)(nil)).
		Return(&models.Department{ID: 1, Name: "IT Department"}, nil)

	req := httptest.NewRequest("POST", "/departments/", bytes.NewBuffer(reqBody))
	w := httptest.NewRecorder()

	h.CreateDepartment(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockUC.AssertExpectations(t)
}

func TestGetDepartmentHandler(t *testing.T) {
	mockUC := new(mocks.MockUseCase)
	h := &Handlers{uc: mockUC}

	dept := &models.Department{ID: 1, Name: "Test Dept"}

	mockUC.On("GetDepartment", uint(1), 1, true).Return(dept, nil)

	req := httptest.NewRequest("GET", "/departments/1", nil)
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	h.GetDepartment(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var got models.Department
	json.NewDecoder(w.Body).Decode(&got)
	assert.Equal(t, dept.Name, got.Name)

	mockUC.AssertExpectations(t)
}

func TestGetDepartment_NotFound(t *testing.T) {
	mockUC := new(mocks.MockUseCase)
	h := &Handlers{uc: mockUC}

	mockUC.On("GetDepartment", uint(999), 1, true).
		Return(nil, errors.New("not found"))

	req := httptest.NewRequest("GET", "/departments/999", nil)
	req.SetPathValue("id", "999")
	w := httptest.NewRecorder()

	h.GetDepartment(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateDepartmentHandler(t *testing.T) {
	mockUC := new(mocks.MockUseCase)
	h := &Handlers{uc: mockUC}

	newName := "Updated Name"
	var parentID uint = 2

	reqBody, _ := json.Marshal(map[string]interface{}{
		"name":      newName,
		"parent_id": parentID,
	})

	mockUC.On("UpdateDepartment", uint(1), mock.Anything, mock.Anything).
		Return(&models.Department{ID: 1, Name: newName}, nil)

	req := httptest.NewRequest("PATCH", "/departments/1", bytes.NewBuffer(reqBody))
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	h.UpdateDepartment(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	mockUC.AssertExpectations(t)
}

func TestDeleteDepartmentHandler(t *testing.T) {
	mockUC := new(mocks.MockUseCase)
	h := &Handlers{uc: mockUC}

	mockUC.On("DeleteDepartment", uint(1)).Return(nil)

	req := httptest.NewRequest("DELETE", "/departments/1", nil)
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	h.DeleteDepartment(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	mockUC.AssertExpectations(t)
}

func TestCreateEmployeeHandler(t *testing.T) {
	mockUC := new(mocks.MockUseCase)
	h := &Handlers{uc: mockUC}

	reqBody, _ := json.Marshal(map[string]interface{}{
		"full_name": "Ivan Ivanov",
		"position":  "Developer",
	})

	mockUC.On("AddEmployee", uint(1), "Ivan Ivanov", "Developer", mock.Anything).
		Return(&models.Employee{ID: 1, FullName: "Ivan Ivanov"}, nil)

	req := httptest.NewRequest("POST", "/departments/1/employees/", bytes.NewBuffer(reqBody))
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	h.CreateEmployee(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	mockUC.AssertExpectations(t)
}
