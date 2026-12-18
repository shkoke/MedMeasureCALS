package models

import "github.com/google/uuid"

// DeviceStatus хранит текущее местоположение и этап жизненного цикла прибора.
type DeviceStatus struct {
	BaseModel
	MedicalDeviceUUID       uuid.UUID     `gorm:"type:uuid;not null;uniqueIndex" json:"medical_device_uuid"`
	MedicalDevice           MedicalDevice `gorm:"foreignKey:MedicalDeviceUUID;constraint:OnDelete:CASCADE" json:"medical_device"`
	Status                  string        `gorm:"not null;default:in_use;check:status IN ('in_use', 'on_verification', 'in_maintenance', 'in_repair', 'quarantine', 'decommissioned')" json:"status"`
	DepartmentUUID          uuid.UUID     `gorm:"type:uuid;not null" json:"department_uuid"`
	Department              Department    `gorm:"foreignKey:DepartmentUUID" json:"department"`
	RoomNumber              string        `gorm:"size:30" json:"room_number"`
	ResponsibleEmployeeUUID *uuid.UUID    `gorm:"type:uuid" json:"responsible_employee_uuid"`
	ResponsibleEmployee     *Employee     `gorm:"foreignKey:ResponsibleEmployeeUUID" json:"responsible_employee,omitempty"`
}
