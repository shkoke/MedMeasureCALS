package models

import "github.com/lib/pq"

// DeviceType описывает тип медицинского средства измерений и нормативные интервалы.
type DeviceType struct {
	BaseModel
	Name                       string         `gorm:"not null;size:120;unique" json:"name"`
	GosreestrNumber            string         `gorm:"not null;size:30" json:"gosreestr_number"`
	RiskClass                  string         `gorm:"not null;size:10;check:risk_class IN ('1', '2a', '2b', '3')" json:"risk_class"`
	VerificationIntervalMonths int            `gorm:"not null;check:verification_interval_months > 0" json:"verification_interval_months"`
	MaintenanceIntervalMonths  int            `gorm:"not null;default:6;check:maintenance_interval_months > 0" json:"maintenance_interval_months"`
	MeasurableUnits            pq.StringArray `gorm:"type:text[]" json:"measurable_units"`
	Description                string         `json:"description"`
}
