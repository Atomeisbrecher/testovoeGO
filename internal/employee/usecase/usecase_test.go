package usecase

import (
	"testing"
	"testovoe/internal/employee/mocks"
	"testovoe/internal/models"
	"testovoe/pkg/httpErrors"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUpdateDepartment_CycleDetected(t *testing.T) {
	mockRepo := new(mocks.PgRepositoryMock)
	u := &departmentUseCase{repo: mockRepo}

	deptID := uint(1)
	newParentID := uint(2)
	var oldParentID uint = 99

	mockRepo.On("GetDepartmentByID", deptID).
		Return(&models.Department{ID: deptID, ParentID: &oldParentID, Name: "OldName"}, nil)

	mockRepo.On("GetDepartmentByID", newParentID).
		Return(&models.Department{ID: newParentID}, nil)

	mockRepo.On("CheckUniqueNameByParent", "OldName", &newParentID).Return(false, nil)

	mockRepo.On("IsDescendant", newParentID, deptID).Return(true, nil)

	_, err := u.UpdateDepartment(deptID, nil, &newParentID)

	assert.Error(t, err)
	assert.Equal(t, httpErrors.ErrDepartmentCycleConflict, err)

	mockRepo.AssertExpectations(t)
}

func TestCreateDepartment_NameConflict(t *testing.T) {
	mockRepo := new(mocks.PgRepositoryMock)
	u := &departmentUseCase{repo: mockRepo}

	name := "HR"
	parentID := uint(1)

	mockRepo.On("GetDepartmentByID", parentID).
		Return(&models.Department{ID: parentID}, nil)

	mockRepo.On("CheckUniqueNameByParent", name, &parentID).Return(true, nil)

	_, err := u.CreateDepartment(name, &parentID)

	assert.Error(t, err)
	assert.Equal(t, httpErrors.ErrDepartmentNameConflict, err)
	mockRepo.AssertExpectations(t)
}

func TestAddEmployee_DepartmentNotFound(t *testing.T) {
	mockRepo := new(mocks.PgRepositoryMock)
	u := &departmentUseCase{repo: mockRepo}

	deptID := uint(999)
	name := "Ivan Ivanov"
	position := "Developer"
	now := time.Now()

	mockRepo.On("GetDepartmentByID", deptID).Return(nil, nil)

	_, err := u.AddEmployee(deptID, name, position, &now)

	assert.Error(t, err)
	assert.Equal(t, httpErrors.NotFound, err)

	mockRepo.AssertNotCalled(t, "CreateEmployee", mock.Anything)
	mockRepo.AssertExpectations(t)
}
