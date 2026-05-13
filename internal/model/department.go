package model

import "time"

type Department struct {
	ID        uint         `gorm:"primaryKey"`
	Name      string       `gorm:"type:varchar(200);not null"`
	ParentID  *uint        `gorm:"index"`
	Parent    *Department  `gorm:"foreignKey:ParentID"`
	Children  []Department `gorm:"foreignKey:ParentID"`
	Employees []Employee   `gorm:"foreignKey:DepartmentID"`
	CreatedAt time.Time
}

func (Department) TableName() string {
	return "departments"
}
