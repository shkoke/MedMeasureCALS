package models

import (
	"time"

	"github.com/google/uuid"
)

// MedicalDevice описывает экземпляр медицинской измерительной техники.
type MedicalDevice struct {
	BaseModel
	SerialNumber     string     `gorm:"not null;size:60;uniqueIndex" json:"serial_number"`
	InventoryNumber  string     `gorm:"not null;size:40;uniqueIndex" json:"inventory_number"`
	DeviceTypeUUID   uuid.UUID  `gorm:"type:uuid;not null" json:"device_type_uuid"`
	DeviceType       DeviceType `gorm:"foreignKey:DeviceTypeUUID" json:"device_type"`
	Manufacturer     string     `gorm:"not null;size:100" json:"manufacturer"`
	ModelName        string     `gorm:"not null;size:100" json:"model_name"`
	RegCertificate   string     `gorm:"not null;size:80" json:"reg_certificate"`
	MeasurementRange string     `gorm:"not null;size:100" json:"measurement_range"`
	AccuracyClass    float64    `gorm:"not null" json:"accuracy_class"`
	PurchaseDate     time.Time  `gorm:"not null" json:"purchase_date"`
	Cost             float64    `gorm:"not null;check:cost > 0" json:"cost"`
	LifespanYears    int        `gorm:"not null;check:lifespan_years > 0" json:"lifespan_years"`
}
