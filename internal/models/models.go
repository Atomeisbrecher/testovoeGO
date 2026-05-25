package models

import "time"

type Department struct {
	ID        uint          `json:"id"`
	Name      string        `json:"name"`
	ParentID  *uint         `json:"parent_id"`
	CreatedAt time.Time     `json:"created_at"`
	Children  []*Department `gorm:"foreignKey:ParentID"`
	Employees []Employee    `json:"employees,omitempty"`
}

type Employee struct {
	ID           uint       `json:"id"`
	DepartmentID uint       `json:"department_id"`
	FullName     string     `json:"full_name"`
	Position     string     `json:"position"`
	HiredAt      *time.Time `json:"hired_at"`
	CreatedAt    time.Time  `json:"created_at"`
}
