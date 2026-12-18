package models

import (
	"time"

	"github.com/google/uuid"
)

// Employee представляет сотрудника ЛПУ или инженера-метролога.
type Employee struct {
	BaseModel
	PersonUUID        uuid.UUID  `gorm:"type:uuid;not null" json:"person_uuid"`
	Person            Person     `gorm:"foreignKey:PersonUUID" json:"person"`
	DepartmentUUID    uuid.UUID  `gorm:"type:uuid;not null" json:"department_uuid"`
	Department        Department `gorm:"foreignKey:DepartmentUUID" json:"department"`
	Position          string     `gorm:"not null;size:120" json:"position"`
	QualificationCert string     `gorm:"size:60" json:"qualification_cert"`
	HireDate          time.Time  `gorm:"not null" json:"hire_date"`
	Status            string     `gorm:"not null;default:active;check:status IN ('active', 'on_leave', 'dismissed')" json:"status"`
}
