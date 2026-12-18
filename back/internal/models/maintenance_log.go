package models

import (
	"time"

	"github.com/google/uuid"
)

// MaintenanceLog фиксирует техническое обслуживание, калибровку и ремонты.
type MaintenanceLog struct {
	BaseModel
	MedicalDeviceUUID       uuid.UUID     `gorm:"type:uuid;not null" json:"medical_device_uuid"`
	MedicalDevice           MedicalDevice `gorm:"foreignKey:MedicalDeviceUUID" json:"medical_device"`
	PerformedDate           time.Time     `gorm:"not null" json:"performed_date"`
	MaintenanceType         string        `gorm:"not null;check:maintenance_type IN ('commissioning', 'scheduled_to', 'calibration', 'repair', 'software_update')" json:"maintenance_type"`
	PerformedByEmployeeUUID uuid.UUID     `gorm:"type:uuid;not null" json:"performed_by_employee_uuid"`
	PerformedByEmployee     Employee      `gorm:"foreignKey:PerformedByEmployeeUUID" json:"performed_by_employee"`
	ServiceOrganization     string        `gorm:"size:150" json:"service_organization"`
	WorkDescription         string        `gorm:"not null" json:"work_description"`
	Cost                    float64       `gorm:"not null;default:0;check:cost >= 0" json:"cost"`
	Result                  string        `gorm:"not null;default:completed;check:result IN ('completed', 'requires_parts', 'unrepairable')" json:"result"`
}
