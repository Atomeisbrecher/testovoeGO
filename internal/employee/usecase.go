package employee

import (
	"testovoe/internal/models"
	"time"
)

type UseCase interface {
	CreateDepartment(name string, parentID *uint) (*models.Department, error)
	GetDepartment(id uint, depth int, includeEmployees bool) (*models.Department, error)
	UpdateDepartment(id uint, name *string, parentID *uint) (*models.Department, error)
	DeleteDepartment(id uint) error
	AddEmployee(deptID uint, fullName string, position string, hiredAt *time.Time) (*models.Employee, error)
}
