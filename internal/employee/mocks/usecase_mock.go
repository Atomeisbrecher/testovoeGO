package mocks

import (
	"testovoe/internal/models"
	"time"

	"github.com/stretchr/testify/mock"
)

type MockUseCase struct {
	mock.Mock
}

func (m *MockUseCase) CreateDepartment(name string, parentID *uint) (*models.Department, error) {
	args := m.Called(name, parentID)
	return args.Get(0).(*models.Department), args.Error(1)
}

func (m *MockUseCase) GetDepartment(id uint, depth int, includeEmployees bool) (*models.Department, error) {
	args := m.Called(id, depth, includeEmployees)

	res := args.Get(0)

	if res == nil {
		return nil, args.Error(1)
	}

	return res.(*models.Department), args.Error(1)
}

func (m *MockUseCase) UpdateDepartment(id uint, name *string, parentID *uint) (*models.Department, error) {
	args := m.Called(id, name, parentID)
	return args.Get(0).(*models.Department), args.Error(1)
}

func (m *MockUseCase) DeleteDepartment(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUseCase) AddEmployee(deptID uint, fullName string, position string, hiredAt *time.Time) (*models.Employee, error) {
	args := m.Called(deptID, fullName, position, hiredAt)
	return args.Get(0).(*models.Employee), args.Error(1)
}
