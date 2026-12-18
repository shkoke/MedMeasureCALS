package models

import (
	"time"

	"github.com/google/uuid"
)

// OperationLog фиксирует время наработки медицинского прибора (в часах).
type OperationLog struct {
	BaseModel
	MedicalDeviceUUID    uuid.UUID     `gorm:"type:uuid;not null" json:"medical_device_uuid"`
	MedicalDevice        MedicalDevice `gorm:"foreignKey:MedicalDeviceUUID" json:"medical_device"`
	OperationDate        time.Time     `gorm:"not null" json:"operation_date"`
	OperatingHours       float64       `gorm:"not null;check:operating_hours > 0" json:"operating_hours"`
	OperatorEmployeeUUID *uuid.UUID    `gorm:"type:uuid" json:"operator_employee_uuid"`
	OperatorEmployee     *Employee     `gorm:"foreignKey:OperatorEmployeeUUID" json:"operator_employee,omitempty"`
	Notes                string        `json:"notes"`
}
