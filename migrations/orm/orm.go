package orm

import (
	"time"
)

//Работа с БД через GORM.

type Department struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:200;not null;uniqueIndex:idx_name_parent" json:"name"`
	ParentID  *uint     `gorm:"index;uniqueIndex:idx_name_parent" json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`

	//При удалении в режиме cascade удаление должно быть каскадным на уровне БД/ORM.
	Children  []Department `gorm:"foreignKey:ParentID;constraint:OnDelete:CASCADE" json:"children,omitempty"`
	Employees []Employee   `gorm:"foreignKey:DepartmentID;constraint:OnDelete:CASCADE" json:"employees,omitempty"`
}

type Employee struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	DepartmentID uint       `gorm:"not null;index" json:"department_id"`
	FullName     string     `gorm:"size:200;not null" json:"full_name"`
	Position     string     `gorm:"size:200;not null" json:"position"`
	HiredAt      *time.Time `gorm:"type:date" json:"hired_at"`
	CreatedAt    time.Time  `json:"created_at"`
}
