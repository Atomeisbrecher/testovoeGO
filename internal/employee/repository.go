package employee

import "testovoe/internal/models"

type Repository interface {
	Create(dept *models.Department) error
	GetDepartmentByID(id uint) (*models.Department, error)
	GetDepartmentFull(id uint, depth int, includeEmployees bool) (*models.Department, error)
	Update(id uint, name *string, parentID *uint) error
	Delete(id uint) error
	CreateEmployee(emp *models.Employee) error

	IsDescendant(parentID, targetID uint) (bool, error)
	CheckUniqueNameByParent(name string, parentID *uint) (bool, error)
}
