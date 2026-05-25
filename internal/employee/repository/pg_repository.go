package repository

import (
	"testovoe/internal/employee"
	"testovoe/internal/models"

	"gorm.io/gorm"
)

type pgRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) employee.Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) Create(dept *models.Department) error {
	return r.db.Create(dept).Error
}

func (r *pgRepository) GetDepartmentByID(id uint) (*models.Department, error) {
	var dept models.Department
	err := r.db.Preload("Employees").First(&dept, id).Error
	return &dept, err
}

func loadChildren(db *gorm.DB, depth int) *gorm.DB {
	if depth <= 0 {
		return db
	}

	return db.Preload("Children", func(db *gorm.DB) *gorm.DB {
		return loadChildren(db, depth-1)
	})
}

func (r *pgRepository) GetDepartmentFull(id uint, depth int, includeEmployees bool) (*models.Department, error) {
	var dept models.Department

	query := r.db.Model(&models.Department{}).Where("id = ?", id)

	if depth > 1 {
		query = loadChildren(query, depth-1)
	} else {
		query = query.Preload("Children")
	}

	if includeEmployees {
		query = query.Preload("Employees", func(db *gorm.DB) *gorm.DB {
			return db.Order("full_name ASC")
		})
	}

	if err := query.First(&dept).Error; err != nil {
		return nil, err
	}

	return &dept, nil
}

func (r *pgRepository) Update(id uint, name *string, parentID *uint) error {
	updates := make(map[string]interface{})
	if name != nil {
		updates["name"] = *name
	}
	if parentID != nil {
		updates["parent_id"] = *parentID
	}

	return r.db.Model(&models.Department{}).Where("id = ?", id).Updates(updates).Error
}

func (r *pgRepository) Delete(id uint) error {
	return r.db.Delete(&models.Department{}, id).Error
}

func (r *pgRepository) CreateEmployee(emp *models.Employee) error {
	return r.db.Create(emp).Error
}

func (r *pgRepository) IsDescendant(parentID, targetID uint) (bool, error) {
	var exists bool

	// SQL запрос: ищем, входит ли наш targetID в потомков от parentID, против циклов используем
	query := `
        WITH RECURSIVE descendants AS (
            SELECT id FROM departments WHERE id = $1
            UNION ALL
            SELECT d.id FROM departments d
            INNER JOIN descendants des ON d.parent_id = des.id
        )
        SELECT EXISTS(SELECT 1 FROM descendants WHERE id = $2);
    `
	err := r.db.Raw(query, targetID, parentID).Scan(&exists).Error
	return exists, err
}

func (r *pgRepository) CheckUniqueNameByParent(name string, parentID *uint) (bool, error) {
	var count int64

	query := r.db.Model(&models.Department{}).Where("name = ?", name)

	// На случай NULL parent_id ищем среди одноуровневых элементов в любом случае
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	err := query.Count(&count).Error

	return count > 0, err
}
