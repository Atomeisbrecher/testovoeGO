package usecase

import (
	"errors"
	"strings"
	"testovoe/internal/employee"
	"testovoe/internal/models"
	"testovoe/pkg/httpErrors"
	"time"
)

type departmentUseCase struct {
	repo employee.Repository
}

func NewDepartmentUseCase(repo employee.Repository) employee.UseCase {
	return &departmentUseCase{repo: repo}
}

// Вся валидация данных происходит на этом уровне (хотя иногда этим обременяют репозиторий a.k.a gateway).
// Это слой бизнес-логики (application)

// CreateDepartment создает новый департамент
func (u *departmentUseCase) CreateDepartment(name string, parentID *uint) (*models.Department, error) {

	// Валидация существования родителя, чтобы не вводить несуществующие департаменты
	if parentID != nil {
		exists, err := u.repo.GetDepartmentByID(*parentID)
		if err != nil {
			return nil, err
		}
		if exists == nil {
			return nil, httpErrors.ErrParentDepartmentNotFound
		}
	}

	//не пустой, длина 1..200
	//пробелы по краям должны триммиться (опционально, но приветствуется)
	name = strings.TrimSpace(name)
	if len(name) < 1 || len(name) > 200 {
		return nil, httpErrors.BadRequest
	}

	//в пределах одного parent названия должны быть уникальны (например, два “Backend” в одном родителе нельзя)
	if exists, _ := u.repo.CheckUniqueNameByParent(name, parentID); exists {
		return nil, httpErrors.ErrDepartmentNameConflict
	}

	dept := &models.Department{
		Name:     name,
		ParentID: parentID,
	}

	if err := u.repo.Create(dept); err != nil {
		return nil, err
	}
	return dept, nil
}

// GetDepartment получает департамент по ID
func (u *departmentUseCase) GetDepartment(id uint, depth int, includeEmployees bool) (*models.Department, error) {
	if id == 0 {
		return nil, errors.New("invalid department ID")
	}

	if depth < 1 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}
	return u.repo.GetDepartmentFull(id, depth, includeEmployees)
}

// UpdateDepartment обновляет данные департамента
func (u *departmentUseCase) UpdateDepartment(id uint, name *string, parentID *uint) (*models.Department, error) {
	// Валидируем на конфликт имён на новом уровне иерархии, на циклы, на некорректные или несуществующие ID
	if id == 0 {
		return nil, errors.New("invalid department ID")
	}

	// Проверка на "самого себя"
	if parentID != nil && id == *parentID {
		return nil, httpErrors.BadRequest
	}

	// Валидация существования родителя, чтобы не вводить несуществующие департаменты
	if parentID != nil {
		exists, err := u.repo.GetDepartmentByID(*parentID)
		if err != nil {
			return nil, err
		}
		if exists == nil {
			return nil, httpErrors.ErrParentDepartmentNotFound
		}
	}

	// Получаем текущие данные
	current, err := u.repo.GetDepartmentByID(id)
	if err != nil || current == nil {
		return nil, httpErrors.NotFound
	}

	// Определяем имя для проверки
	newName := current.Name
	if name != nil {
		newName = strings.TrimSpace(*name)
	}

	// Валидация имени
	if name != nil && (len(newName) < 1 || len(newName) > 200) {
		return nil, httpErrors.BadRequest
	}

	// Проверка уникальности в рамках нового родителя
	if (parentID != nil && *parentID != *current.ParentID) || (name != nil && *name != current.Name) {
		exists, _ := u.repo.CheckUniqueNameByParent(newName, parentID)
		if exists {
			return nil, httpErrors.ErrDepartmentNameConflict
		}
	}

	if parentID != nil {
		// Если новый родитель есть потомок текущего департамента, то это цикл и это плохо
		isCycle, err := u.repo.IsDescendant(*parentID, id)
		if err != nil {
			return nil, err
		}
		if isCycle {
			return nil, httpErrors.ErrDepartmentCycleConflict // Возвращаем 409
		}
	}

	if err := u.repo.Update(id, name, parentID); err != nil {
		return nil, err
	}

	return u.repo.GetDepartmentByID(id)
}

// DeleteDepartment удаляет департамент
func (u *departmentUseCase) DeleteDepartment(id uint) error {
	if id == 0 {
		return errors.New("invalid department ID")
	}
	return u.repo.Delete(id)
}

// AddEmployee добавляет сотрудника в департамент
func (u *departmentUseCase) AddEmployee(deptID uint, fullName string, position string, hiredAt *time.Time) (*models.Employee, error) {
	fullName = strings.TrimSpace(fullName)
	position = strings.TrimSpace(position)

	// full_name: не пустой, длина 1..200
	if len(fullName) < 1 || len(fullName) > 200 {
		return nil, httpErrors.BadRequest
	}

	// position: не пустой, длина 1..200
	if len(position) < 1 || len(position) > 200 {
		return nil, httpErrors.BadRequest
	}

	// Нельзя создать сотрудника в несуществующем подразделении (404).
	exists, err := u.repo.GetDepartmentByID(deptID)
	if err != nil {
		return nil, err
	}
	if exists == nil {
		return nil, httpErrors.NotFound
	}

	employee := &models.Employee{
		DepartmentID: deptID,
		FullName:     fullName,
		Position:     position,
		HiredAt:      hiredAt,
	}

	if err := u.repo.CreateEmployee(employee); err != nil {
		return nil, err
	}

	return employee, nil
}
