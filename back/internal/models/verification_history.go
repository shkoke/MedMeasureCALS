package models

import (
	"time"

	"github.com/google/uuid"
)

// VerificationHistory фиксирует результаты метрологических поверок (ФГИС «Аршин»).
type VerificationHistory struct {
	BaseModel
	MedicalDeviceUUID      uuid.UUID     `gorm:"type:uuid;not null" json:"medical_device_uuid"`
	MedicalDevice          MedicalDevice `gorm:"foreignKey:MedicalDeviceUUID" json:"medical_device"`
	VerificationDate       time.Time     `gorm:"not null" json:"verification_date"`
	VerificationType       string        `gorm:"not null;default:periodic;check:verification_type IN ('primary', 'periodic', 'extraordinary')" json:"verification_type"`
	Result                 string        `gorm:"not null;check:result IN ('passed', 'failed')" json:"result"`
	CertificateNumber      string        `gorm:"size:60;unique" json:"certificate_number"`
	VerifyingOrganization  string        `gorm:"not null;size:150" json:"verifying_organization"`
	VerifiedByEmployeeUUID uuid.UUID     `gorm:"type:uuid;not null" json:"verified_by_employee_uuid"`
	VerifiedByEmployee     Employee      `gorm:"foreignKey:VerifiedByEmployeeUUID" json:"verified_by_employee"`
	Notes                  string        `json:"notes"`
}
