package reports

import (
	"time"

	"github.com/google/uuid"
)

// VerificationDueReport описывает прибор, подлежащий поверке или уже просроченный.
type VerificationDueReport struct {
	DeviceID              uuid.UUID `json:"device_id"`
	SerialNumber          string    `json:"serial_number"`
	InventoryNumber       string    `json:"inventory_number"`
	ModelName             string    `json:"model_name"`
	DeviceTypeName        string    `json:"device_type_name"`
	GosreestrNumber       string    `json:"gosreestr_number"`
	RiskClass             string    `json:"risk_class"`
	DepartmentName        string    `json:"department_name"`
	LastVerification      time.Time `json:"last_verification"`
	NextVerification      time.Time `json:"next_verification"`
	DaysRemaining         int       `json:"days_remaining"`
	Status                string    `json:"status"`
	VerifyingOrganization string    `json:"verifying_organization"`
	ResponsiblePerson     string    `json:"responsible_person"`
}

// DepreciationReport содержит расчёт линейной амортизации медицинского СИ.
type DepreciationReport struct {
	DeviceID            uuid.UUID `json:"device_id"`
	SerialNumber        string    `json:"serial_number"`
	InventoryNumber     string    `json:"inventory_number"`
	Manufacturer        string    `json:"manufacturer"`
	ModelName           string    `json:"model_name"`
	DeviceTypeName      string    `json:"device_type_name"`
	DepartmentName      string    `json:"department_name"`
	PurchaseDate        time.Time `json:"purchase_date"`
	OriginalCost        float64   `json:"original_cost"`
	LifespanYears       int       `json:"lifespan_years"`
	YearsInService      float64   `json:"years_in_service"`
	AnnualDepreciation  float64   `json:"annual_depreciation"`
	MonthlyDepreciation float64   `json:"monthly_depreciation"`
	AccumulatedDepr     float64   `json:"accumulated_depr"`
	ResidualValue       float64   `json:"residual_value"`
	DepreciationPercent float64   `json:"depreciation_percent"`
}

// MaintenanceReport описывает статистику ТО и ремонтов по каждому прибору.
type MaintenanceReport struct {
	DeviceID                  uuid.UUID  `json:"device_id"`
	SerialNumber              string     `json:"serial_number"`
	InventoryNumber           string     `json:"inventory_number"`
	ModelName                 string     `json:"model_name"`
	DeviceTypeName            string     `json:"device_type_name"`
	DepartmentName            string     `json:"department_name"`
	MaintenanceIntervalMonths int        `json:"maintenance_interval_months"`
	TotalWorks                int        `json:"total_works"`
	RepairsCount              int        `json:"repairs_count"`
	TotalCost                 float64    `json:"total_cost"`
	LastMaintenanceDate       *time.Time `json:"last_maintenance_date"`
	NextMaintenanceDate       time.Time  `json:"next_maintenance_date"`
	DaysRemaining             int        `json:"days_remaining"`
	MaintenanceStatus         string     `json:"maintenance_status"`
}

// OperatingTimeReport содержит суммарное время наработки каждого активного прибора.
type OperatingTimeReport struct {
	DeviceID        uuid.UUID  `json:"device_id"`
	InventoryNumber string     `json:"inventory_number"`
	SerialNumber    string     `json:"serial_number"`
	ModelName       string     `json:"model_name"`
	DeviceTypeName  string     `json:"device_type_name"`
	DepartmentName  string     `json:"department_name"`
	SessionsCount   int        `json:"sessions_count"`
	TotalHours      float64    `json:"total_hours"`
	FirstRecordDate *time.Time `json:"first_record_date"`
	LastRecordDate  *time.Time `json:"last_record_date"`
}

// DeviceGroupReport отражает состав и стоимость парка в разрезе типов (групп) мед. СИ.
type DeviceGroupReport struct {
	TypeID                     uuid.UUID `json:"type_id"`
	TypeName                   string    `json:"type_name"`
	GosreestrNumber            string    `json:"gosreestr_number"`
	RiskClass                  string    `json:"risk_class"`
	VerificationIntervalMonths int       `json:"verification_interval_months"`
	DeviceCount                int       `json:"device_count"`
	TotalValue                 float64   `json:"total_value"`
	DevicesList                string    `json:"devices_list"`
}

// SpecificationReport содержит метрологические и технические характеристики медприборов.
type SpecificationReport struct {
	DeviceID         uuid.UUID `json:"device_id"`
	InventoryNumber  string    `json:"inventory_number"`
	SerialNumber     string    `json:"serial_number"`
	DeviceTypeName   string    `json:"device_type_name"`
	GosreestrNumber  string    `json:"gosreestr_number"`
	RiskClass        string    `json:"risk_class"`
	Manufacturer     string    `json:"manufacturer"`
	ModelName        string    `json:"model_name"`
	RegCertificate   string    `json:"reg_certificate"`
	MeasurementRange string    `json:"measurement_range"`
	AccuracyClass    float64   `json:"accuracy_class"`
	MeasurableUnits  string    `json:"measurable_units"`
	DepartmentName   string    `json:"department_name"`
}

// InVerificationReport содержит список приборов, находящихся на поверке в данный момент.
type InVerificationReport struct {
	DeviceID             uuid.UUID  `json:"device_id"`
	InventoryNumber      string     `json:"inventory_number"`
	SerialNumber         string     `json:"serial_number"`
	ModelName            string     `json:"model_name"`
	DeviceTypeName       string     `json:"device_type_name"`
	GosreestrNumber      string     `json:"gosreestr_number"`
	DepartmentName       string     `json:"department_name"`
	RoomNumber           string     `json:"room_number"`
	ResponsiblePerson    string     `json:"responsible_person"`
	LastVerificationDate *time.Time `json:"last_verification_date"`
}

// DeviceSummaryReport агрегирует ключевые CALS-метрики парка медицинской измерительной техники.
type DeviceSummaryReport struct {
	TotalCount            int                 `json:"total_count"`
	TotalValue            float64             `json:"total_value"`
	TotalResidualValue    float64             `json:"total_residual_value"`
	AnnualMaintenanceCost float64             `json:"annual_maintenance_cost"`
	TotalOperatingHours   float64             `json:"total_operating_hours"`
	ByStatus              map[string]int      `json:"by_status"`
	ByRiskClass           map[string]int      `json:"by_risk_class"`
	ByDepartment          []DepartmentSummary `json:"by_department"`
	ByType                []TypeSummary       `json:"by_type"`
	VerificationStats     VerificationStats   `json:"verification_stats"`
	MaintenanceStats      MaintenanceStats    `json:"maintenance_stats"`
}

type DepartmentSummary struct {
	DepartmentID   uuid.UUID `json:"department_id"`
	DepartmentName string    `json:"department_name"`
	DeviceCount    int       `json:"device_count"`
	TotalValue     float64   `json:"total_value"`
	ResidualValue  float64   `json:"residual_value"`
}

type TypeSummary struct {
	TypeID          uuid.UUID `json:"type_id"`
	TypeName        string    `json:"type_name"`
	GosreestrNumber string    `json:"gosreestr_number"`
	RiskClass       string    `json:"risk_class"`
	DeviceCount     int       `json:"device_count"`
	TotalValue      float64   `json:"total_value"`
}

type VerificationStats struct {
	OverdueCount    int     `json:"overdue_count"`
	DueThisMonth    int     `json:"due_this_month"`
	DueNextMonth    int     `json:"due_next_month"`
	VerifiedCount   int     `json:"verified_count"`
	PassRatePercent float64 `json:"pass_rate_percent"`
}

type MaintenanceStats struct {
	TotalLogsThisYear  int `json:"total_logs_this_year"`
	RepairsThisYear    int `json:"repairs_this_year"`
	ScheduledTOOverdue int `json:"scheduled_to_overdue"`
}

// EmployeeReport отражает закреплённые приборы и метрологическую нагрузку сотрудников.
type EmployeeReport struct {
	EmployeeID           uuid.UUID  `json:"employee_id"`
	FullName             string     `json:"full_name"`
	Position             string     `json:"position"`
	DepartmentName       string     `json:"department_name"`
	QualificationCert    string     `json:"qualification_cert"`
	AssignedDevicesCount int        `json:"assigned_devices_count"`
	AssignedDevices      string     `json:"assigned_devices"`
	VerificationsCount   int        `json:"verifications_count"`
	MaintenanceCount     int        `json:"maintenance_count"`
	LastActivityDate     *time.Time `json:"last_activity_date"`
}

// DepartmentReport отражает оснащённость и метрологическую дисциплину отделений ЛПУ.
type DepartmentReport struct {
	DepartmentID          uuid.UUID      `json:"department_id"`
	DepartmentName        string         `json:"department_name"`
	DepartmentCode        string         `json:"department_code"`
	Building              string         `json:"building"`
	DeviceCount           int            `json:"device_count"`
	EmployeeCount         int            `json:"employee_count"`
	TotalDeviceValue      float64        `json:"total_device_value"`
	TotalMaintenanceCost  float64        `json:"total_maintenance_cost"`
	DevicesByStatus       map[string]int `json:"devices_by_status"`
	OverdueVerifications  int            `json:"overdue_verifications"`
	UpcomingVerifications int            `json:"upcoming_verifications"`
	DevicesList           string         `json:"devices_list"`
}

// ReportFilters хранит параметры фильтрации отчётов.
type ReportFilters struct {
	DepartmentID *uuid.UUID `query:"department_id"`
	DeviceTypeID *uuid.UUID `query:"device_type_id"`
	DateFrom     *time.Time `query:"date_from"`
	DateTo       *time.Time `query:"date_to"`
	Status       *string    `query:"status"`
}
