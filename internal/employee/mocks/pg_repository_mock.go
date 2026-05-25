package mocks

import (
	"testovoe/internal/models"

	"github.com/stretchr/testify/mock"
)

type PgRepositoryMock struct {
	mock.Mock
}

func (m *PgRepositoryMock) Create(dept *models.Department) error {
	return m.Called(dept).Error(0)
}

func (m *PgRepositoryMock) GetDepartmentByID(id uint) (*models.Department, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Department), args.Error(1)
}

func (m *PgRepositoryMock) GetDepartmentFull(id uint, depth int, includeEmployees bool) (*models.Department, error) {
	args := m.Called(id, depth, includeEmployees)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Department), args.Error(1)
}

func (m *PgRepositoryMock) Update(id uint, name *string, parentID *uint) error {
	return m.Called(id, name, parentID).Error(0)
}

func (m *PgRepositoryMock) Delete(id uint) error {
	return m.Called(id).Error(0)
}

func (m *PgRepositoryMock) CreateEmployee(emp *models.Employee) error {
	return m.Called(emp).Error(0)
}

func (m *PgRepositoryMock) IsDescendant(parentID, targetID uint) (bool, error) {
	args := m.Called(parentID, targetID)
	return args.Bool(0), args.Error(1)
}

func (m *PgRepositoryMock) CheckUniqueNameByParent(name string, parentID *uint) (bool, error) {
	args := m.Called(name, parentID)
	return args.Bool(0), args.Error(1)
}
