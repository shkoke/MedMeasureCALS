package reports

import (
	"MedMeasureCALS/internal/models"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReportService struct {
	db *gorm.DB
}

func NewReportService(db *gorm.DB) *ReportService {
	return &ReportService{db: db}
}

type deviceWithDetails struct {
	models.MedicalDevice
	DeviceTypeName             string    `gorm:"column:device_type_name"`
	GosreestrNumber            string    `gorm:"column:gosreestr_number"`
	RiskClass                  string    `gorm:"column:risk_class"`
	VerificationIntervalMonths int       `gorm:"column:verification_interval_months"`
	MaintenanceIntervalMonths  int       `gorm:"column:maintenance_interval_months"`
	DepartmentName             string    `gorm:"column:department_name"`
	DepartmentUUID             uuid.UUID `gorm:"column:department_uuid"`
	CurrentStatus              string    `gorm:"column:current_status"`
}

type lastVerification struct {
	MedicalDeviceUUID     uuid.UUID
	VerificationDate      time.Time
	VerifyingOrganization string
	VerifierLastName      string
	VerifierFirstName     string
	VerifierMiddleName    string
}

func (s *ReportService) fetchActiveDevices(filters ReportFilters, excludeDecommissioned bool) ([]deviceWithDetails, error) {
	var list []deviceWithDetails

	query := s.db.Model(&models.MedicalDevice{}).
		Select(`
			medical_devices.*,
			device_types.name AS device_type_name,
			device_types.gosreestr_number,
			device_types.risk_class,
			device_types.verification_interval_months,
			device_types.maintenance_interval_months,
			departments.name AS department_name,
			device_statuses.department_uuid,
			device_statuses.status AS current_status
		`).
		Joins("JOIN device_types ON medical_devices.device_type_uuid = device_types.id AND device_types.deleted_at IS NULL").
		Joins("JOIN device_statuses ON device_statuses.medical_device_uuid = medical_devices.id AND device_statuses.deleted_at IS NULL").
		Joins("JOIN departments ON device_statuses.department_uuid = departments.id AND departments.deleted_at IS NULL")

	if excludeDecommissioned {
		query = query.Where("device_statuses.status != ?", "decommissioned")
	}
	if filters.DepartmentID != nil {
		query = query.Where("device_statuses.department_uuid = ?", *filters.DepartmentID)
	}
	if filters.DeviceTypeID != nil {
		query = query.Where("medical_devices.device_type_uuid = ?", *filters.DeviceTypeID)
	}
	if filters.Status != nil {
		query = query.Where("device_statuses.status = ?", *filters.Status)
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// GetVerificationsDueThisMonth возвращает приборы с поверкой в текущем месяце или просроченные.
func (s *ReportService) GetVerificationsDueThisMonth(filters ReportFilters) ([]VerificationDueReport, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0).Add(-time.Nanosecond)
	from := startOfMonth.AddDate(-5, 0, 0)
	return s.GetVerificationsDueInPeriod(from, endOfMonth, filters)
}

// GetVerificationsDueInPeriod возвращает приборы, подлежащие поверке в указанном диапазоне дат.
func (s *ReportService) GetVerificationsDueInPeriod(from, to time.Time, filters ReportFilters) ([]VerificationDueReport, error) {
	devices, err := s.fetchActiveDevices(filters, true)
	if err != nil {
		return nil, err
	}
	if len(devices) == 0 {
		return []VerificationDueReport{}, nil
	}

	deviceIDs := make([]uuid.UUID, len(devices))
	for i, d := range devices {
		deviceIDs[i] = d.ID
	}

	lastVerifs := s.getLastVerifications(deviceIDs)
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	results := make([]VerificationDueReport, 0)
	for _, dev := range devices {
		var lastDate time.Time
		var nextDate time.Time
		var org string
		var responsible string

		if lv, ok := lastVerifs[dev.ID]; ok {
			lastDate = lv.VerificationDate
			nextDate = lv.VerificationDate.AddDate(0, dev.VerificationIntervalMonths, 0)
			org = lv.VerifyingOrganization
			responsible = buildFullName(lv.VerifierLastName, lv.VerifierFirstName, lv.VerifierMiddleName)
		} else {
			lastDate = dev.PurchaseDate
			nextDate = dev.PurchaseDate.AddDate(0, dev.VerificationIntervalMonths, 0)
			org = "Первичная поверка производителя"
			responsible = "Не назначен"
		}

		if nextDate.Before(from) || nextDate.After(to) {
			continue
		}

		nextDay := time.Date(nextDate.Year(), nextDate.Month(), nextDate.Day(), 0, 0, 0, 0, now.Location())
		daysRemaining := int(math.Round(nextDay.Sub(today).Hours() / 24))

		results = append(results, VerificationDueReport{
			DeviceID:              dev.ID,
			SerialNumber:          dev.SerialNumber,
			InventoryNumber:       dev.InventoryNumber,
			ModelName:             dev.ModelName,
			DeviceTypeName:        dev.DeviceTypeName,
			GosreestrNumber:       dev.GosreestrNumber,
			RiskClass:             dev.RiskClass,
			DepartmentName:        dev.DepartmentName,
			LastVerification:      lastDate,
			NextVerification:      nextDate,
			DaysRemaining:         daysRemaining,
			Status:                calculateDueStatus(daysRemaining),
			VerifyingOrganization: org,
			ResponsiblePerson:     responsible,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].DaysRemaining < results[j].DaysRemaining
	})

	return results, nil
}

func (s *ReportService) getLastVerifications(deviceIDs []uuid.UUID) map[uuid.UUID]lastVerification {
	result := make(map[uuid.UUID]lastVerification)
	if len(deviceIDs) == 0 {
		return result
	}

	var histories []models.VerificationHistory
	err := s.db.
		Preload("VerifiedByEmployee").
		Preload("VerifiedByEmployee.Person").
		Where("medical_device_uuid IN ? AND result = ?", deviceIDs, "passed").
		Order("verification_date DESC, created_at DESC").
		Find(&histories).Error
	if err != nil {
		return result
	}

	for _, vh := range histories {
		if _, exists := result[vh.MedicalDeviceUUID]; exists {
			continue
		}
		lv := lastVerification{
			MedicalDeviceUUID:     vh.MedicalDeviceUUID,
			VerificationDate:      vh.VerificationDate,
			VerifyingOrganization: vh.VerifyingOrganization,
		}
		if vh.VerifiedByEmployee.ID != uuid.Nil && vh.VerifiedByEmployee.Person.ID != uuid.Nil {
			lv.VerifierLastName = vh.VerifiedByEmployee.Person.LastName
			lv.VerifierFirstName = vh.VerifiedByEmployee.Person.FirstName
			lv.VerifierMiddleName = vh.VerifiedByEmployee.Person.MiddleName
		}
		result[vh.MedicalDeviceUUID] = lv
	}

	return result
}

// GetDepreciationReport рассчитывает линейную амортизацию медицинских СИ.
func (s *ReportService) GetDepreciationReport(filters ReportFilters) ([]DepreciationReport, error) {
	devices, err := s.fetchActiveDevices(filters, false)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	results := make([]DepreciationReport, 0, len(devices))

	for _, dev := range devices {
		r := DepreciationReport{
			DeviceID:        dev.ID,
			SerialNumber:    dev.SerialNumber,
			InventoryNumber: dev.InventoryNumber,
			Manufacturer:    dev.Manufacturer,
			ModelName:       dev.ModelName,
			DeviceTypeName:  dev.DeviceTypeName,
			DepartmentName:  dev.DepartmentName,
			PurchaseDate:    dev.PurchaseDate,
			OriginalCost:    dev.Cost,
			LifespanYears:   dev.LifespanYears,
		}

		years := now.Sub(dev.PurchaseDate).Hours() / 24 / 365.25
		if years < 0 {
			years = 0
		}
		r.YearsInService = round2(years)

		if dev.LifespanYears > 0 {
			r.AnnualDepreciation = round2(dev.Cost / float64(dev.LifespanYears))
			r.MonthlyDepreciation = round2(r.AnnualDepreciation / 12)
		}

		rawAcc := (dev.Cost / float64(maxInt(dev.LifespanYears, 1))) * years
		r.AccumulatedDepr = round2(math.Min(rawAcc, dev.Cost))
		r.ResidualValue = round2(math.Max(dev.Cost-r.AccumulatedDepr, 0))

		if dev.Cost > 0 {
			r.DepreciationPercent = round2((r.AccumulatedDepr / dev.Cost) * 100)
		}

		results = append(results, r)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].DepreciationPercent > results[j].DepreciationPercent
	})

	return results, nil
}

// GetMaintenanceReport строит отчёт по ТО, калибровкам и ремонтам по каждому прибору.
func (s *ReportService) GetMaintenanceReport(filters ReportFilters) ([]MaintenanceReport, error) {
	devices, err := s.fetchActiveDevices(filters, true)
	if err != nil {
		return nil, err
	}
	if len(devices) == 0 {
		return []MaintenanceReport{}, nil
	}

	deviceIDs := make([]uuid.UUID, len(devices))
	for i, d := range devices {
		deviceIDs[i] = d.ID
	}

	var logs []models.MaintenanceLog
	if err := s.db.
		Where("medical_device_uuid IN ?", deviceIDs).
		Order("performed_date DESC").
		Find(&logs).Error; err != nil {
		return nil, err
	}

	type agg struct {
		totalWorks   int
		repairsCount int
		totalCost    float64
		lastDate     *time.Time
	}
	aggByDevice := make(map[uuid.UUID]*agg)
	for _, l := range logs {
		entry, ok := aggByDevice[l.MedicalDeviceUUID]
		if !ok {
			d := l.PerformedDate
			entry = &agg{lastDate: &d}
			aggByDevice[l.MedicalDeviceUUID] = entry
		}
		entry.totalWorks++
		if l.MaintenanceType == "repair" {
			entry.repairsCount++
		}
		entry.totalCost += l.Cost
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	results := make([]MaintenanceReport, 0, len(devices))

	for _, dev := range devices {
		var totalWorks, repairsCount int
		var totalCost float64
		var lastDate *time.Time
		baseDate := dev.PurchaseDate

		if entry, ok := aggByDevice[dev.ID]; ok {
			totalWorks = entry.totalWorks
			repairsCount = entry.repairsCount
			totalCost = round2(entry.totalCost)
			lastDate = entry.lastDate
			if lastDate != nil {
				baseDate = *lastDate
			}
		}

		interval := dev.MaintenanceIntervalMonths
		if interval <= 0 {
			interval = 6
		}
		nextDate := baseDate.AddDate(0, interval, 0)
		nextDay := time.Date(nextDate.Year(), nextDate.Month(), nextDate.Day(), 0, 0, 0, 0, now.Location())
		daysRemaining := int(math.Round(nextDay.Sub(today).Hours() / 24))

		results = append(results, MaintenanceReport{
			DeviceID:                  dev.ID,
			SerialNumber:              dev.SerialNumber,
			InventoryNumber:           dev.InventoryNumber,
			ModelName:                 dev.ModelName,
			DeviceTypeName:            dev.DeviceTypeName,
			DepartmentName:            dev.DepartmentName,
			MaintenanceIntervalMonths: interval,
			TotalWorks:                totalWorks,
			RepairsCount:              repairsCount,
			TotalCost:                 totalCost,
			LastMaintenanceDate:       lastDate,
			NextMaintenanceDate:       nextDate,
			DaysRemaining:             daysRemaining,
			MaintenanceStatus:         calculateDueStatus(daysRemaining),
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].DaysRemaining < results[j].DaysRemaining
	})

	return results, nil
}

// GetOperatingTimeReport читает сводку наработки из представления v_devices_operating_time.
func (s *ReportService) GetOperatingTimeReport(filters ReportFilters) ([]OperatingTimeReport, error) {
	var results []OperatingTimeReport
	query := s.db.Table("v_devices_operating_time").
		Select("device_id, inventory_number, serial_number, model_name, device_type_name, department_name, sessions_count, total_hours, first_record_date, last_record_date")

	if filters.DepartmentID != nil {
		query = query.Where("department_id = ?", *filters.DepartmentID)
	}
	if filters.DeviceTypeID != nil {
		query = query.Where("device_type_id = ?", *filters.DeviceTypeID)
	}

	if err := query.Order("total_hours DESC, inventory_number ASC").Scan(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// GetDeviceGroupsReport формирует отчёт по группам (типам) медицинских СИ.
func (s *ReportService) GetDeviceGroupsReport(filters ReportFilters) ([]DeviceGroupReport, error) {
	devices, err := s.fetchActiveDevices(filters, false)
	if err != nil {
		return nil, err
	}

	var types []models.DeviceType
	typeQuery := s.db.Model(&models.DeviceType{}).Order("name ASC")
	if filters.DeviceTypeID != nil {
		typeQuery = typeQuery.Where("id = ?", *filters.DeviceTypeID)
	}
	if err := typeQuery.Find(&types).Error; err != nil {
		return nil, err
	}

	typeMap := make(map[uuid.UUID]*DeviceGroupReport, len(types))
	typeNames := make(map[uuid.UUID][]string)
	for _, dt := range types {
		typeMap[dt.ID] = &DeviceGroupReport{
			TypeID:                     dt.ID,
			TypeName:                   dt.Name,
			GosreestrNumber:            dt.GosreestrNumber,
			RiskClass:                  dt.RiskClass,
			VerificationIntervalMonths: dt.VerificationIntervalMonths,
		}
	}

	for _, dev := range devices {
		entry, ok := typeMap[dev.DeviceTypeUUID]
		if !ok {
			continue
		}
		entry.DeviceCount++
		entry.TotalValue = round2(entry.TotalValue + dev.Cost)
		typeNames[dev.DeviceTypeUUID] = append(typeNames[dev.DeviceTypeUUID], fmt.Sprintf("%s (%s)", dev.ModelName, dev.InventoryNumber))
	}

	results := make([]DeviceGroupReport, 0, len(types))
	for _, dt := range types {
		entry := typeMap[dt.ID]
		if filters.DepartmentID != nil && entry.DeviceCount == 0 {
			continue
		}
		if len(typeNames[dt.ID]) > 0 {
			entry.DevicesList = strings.Join(typeNames[dt.ID], ", ")
		} else {
			entry.DevicesList = "—"
		}
		results = append(results, *entry)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].DeviceCount > results[j].DeviceCount
	})
	return results, nil
}

// GetSpecificationsReport читает технические характеристики из представления v_devices_specifications.
func (s *ReportService) GetSpecificationsReport(filters ReportFilters) ([]SpecificationReport, error) {
	var results []SpecificationReport
	query := s.db.Table("v_devices_specifications").
		Select("device_id, inventory_number, serial_number, device_type_name, gosreestr_number, risk_class, manufacturer, model_name, reg_certificate, measurement_range, accuracy_class, measurable_units, department_name")

	if filters.DepartmentID != nil {
		query = query.Where("department_id = ?", *filters.DepartmentID)
	}
	if filters.DeviceTypeID != nil {
		query = query.Where("device_type_id = ?", *filters.DeviceTypeID)
	}

	if err := query.Order("inventory_number ASC").Scan(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// GetInVerificationReport читает приборы со статусом on_verification из представления v_devices_in_verification.
func (s *ReportService) GetInVerificationReport(filters ReportFilters) ([]InVerificationReport, error) {
	var results []InVerificationReport
	query := s.db.Table("v_devices_in_verification").
		Select("device_id, inventory_number, serial_number, model_name, device_type_name, gosreestr_number, department_name, room_number, responsible_person, last_verification_date")

	if filters.DepartmentID != nil {
		query = query.Where("department_id = ?", *filters.DepartmentID)
	}
	if filters.DeviceTypeID != nil {
		query = query.Where("device_type_id = ?", *filters.DeviceTypeID)
	}

	if err := query.Order("inventory_number ASC").Scan(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// GetDeviceSummary строит сводный CALS-отчёт по парку медицинской измерительной техники.
func (s *ReportService) GetDeviceSummary(filters ReportFilters) (*DeviceSummaryReport, error) {
	report := &DeviceSummaryReport{
		ByStatus:    make(map[string]int),
		ByRiskClass: make(map[string]int),
	}

	devices, err := s.fetchActiveDevices(filters, false)
	if err != nil {
		return nil, err
	}

	report.TotalCount = len(devices)
	deptMap := make(map[uuid.UUID]*DepartmentSummary)
	typeMap := make(map[uuid.UUID]*TypeSummary)
	deviceIDs := make([]uuid.UUID, 0, len(devices))

	depreciationList, err := s.GetDepreciationReport(filters)
	if err != nil {
		return nil, err
	}
	residualByDevice := make(map[uuid.UUID]float64, len(depreciationList))
	for _, d := range depreciationList {
		residualByDevice[d.DeviceID] = d.ResidualValue
		report.TotalResidualValue += d.ResidualValue
	}
	report.TotalResidualValue = round2(report.TotalResidualValue)

	for _, dev := range devices {
		deviceIDs = append(deviceIDs, dev.ID)
		report.TotalValue += dev.Cost
		report.ByStatus[dev.CurrentStatus]++
		report.ByRiskClass[dev.RiskClass]++

		ds, ok := deptMap[dev.DepartmentUUID]
		if !ok {
			ds = &DepartmentSummary{
				DepartmentID:   dev.DepartmentUUID,
				DepartmentName: dev.DepartmentName,
			}
			deptMap[dev.DepartmentUUID] = ds
		}
		ds.DeviceCount++
		ds.TotalValue = round2(ds.TotalValue + dev.Cost)
		ds.ResidualValue = round2(ds.ResidualValue + residualByDevice[dev.ID])

		ts, ok := typeMap[dev.DeviceTypeUUID]
		if !ok {
			ts = &TypeSummary{
				TypeID:          dev.DeviceTypeUUID,
				TypeName:        dev.DeviceTypeName,
				GosreestrNumber: dev.GosreestrNumber,
				RiskClass:       dev.RiskClass,
			}
			typeMap[dev.DeviceTypeUUID] = ts
		}
		ts.DeviceCount++
		ts.TotalValue = round2(ts.TotalValue + dev.Cost)
	}
	report.TotalValue = round2(report.TotalValue)

	if len(deviceIDs) > 0 {
		var totalHours float64
		s.db.Model(&models.OperationLog{}).
			Select("COALESCE(SUM(operating_hours), 0)").
			Where("medical_device_uuid IN ?", deviceIDs).
			Scan(&totalHours)
		report.TotalOperatingHours = round2(totalHours)
	}

	for _, ds := range deptMap {
		report.ByDepartment = append(report.ByDepartment, *ds)
	}
	sort.Slice(report.ByDepartment, func(i, j int) bool {
		return report.ByDepartment[i].TotalValue > report.ByDepartment[j].TotalValue
	})

	for _, ts := range typeMap {
		report.ByType = append(report.ByType, *ts)
	}
	sort.Slice(report.ByType, func(i, j int) bool {
		return report.ByType[i].DeviceCount > report.ByType[j].DeviceCount
	})

	report.VerificationStats = s.calculateVerificationStats(filters, deviceIDs)
	report.MaintenanceStats, report.AnnualMaintenanceCost = s.calculateMaintenanceStats(filters, deviceIDs)

	return report, nil
}

func (s *ReportService) calculateVerificationStats(filters ReportFilters, deviceIDs []uuid.UUID) VerificationStats {
	var stats VerificationStats

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0).Add(-time.Nanosecond)
	endOfNextMonth := startOfMonth.AddDate(0, 2, 0).Add(-time.Nanosecond)

	verifications, err := s.GetVerificationsDueInPeriod(
		now.AddDate(-5, 0, 0),
		endOfNextMonth,
		filters,
	)
	if err == nil {
		for _, v := range verifications {
			switch {
			case v.NextVerification.Before(today):
				stats.OverdueCount++
			case !v.NextVerification.After(endOfMonth):
				stats.DueThisMonth++
			case !v.NextVerification.After(endOfNextMonth):
				stats.DueNextMonth++
			}
		}
	}

	if len(deviceIDs) > 0 {
		startOfYear := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
		var verifiedThisYear, passedThisYear int64

		s.db.Model(&models.VerificationHistory{}).
			Where("medical_device_uuid IN ? AND verification_date >= ?", deviceIDs, startOfYear).
			Count(&verifiedThisYear)

		s.db.Model(&models.VerificationHistory{}).
			Where("medical_device_uuid IN ? AND verification_date >= ? AND result = ?", deviceIDs, startOfYear, "passed").
			Count(&passedThisYear)

		stats.VerifiedCount = int(verifiedThisYear)
		if verifiedThisYear > 0 {
			stats.PassRatePercent = round2(float64(passedThisYear) / float64(verifiedThisYear) * 100)
		} else {
			stats.PassRatePercent = 100
		}
	}

	return stats
}

func (s *ReportService) calculateMaintenanceStats(filters ReportFilters, deviceIDs []uuid.UUID) (MaintenanceStats, float64) {
	var stats MaintenanceStats
	var annualCost float64

	if len(deviceIDs) > 0 {
		now := time.Now()
		startOfYear := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())

		var totalLogs, repairs int64
		s.db.Model(&models.MaintenanceLog{}).
			Where("medical_device_uuid IN ? AND performed_date >= ?", deviceIDs, startOfYear).
			Count(&totalLogs)

		s.db.Model(&models.MaintenanceLog{}).
			Where("medical_device_uuid IN ? AND performed_date >= ? AND maintenance_type = ?", deviceIDs, startOfYear, "repair").
			Count(&repairs)

		s.db.Model(&models.MaintenanceLog{}).
			Select("COALESCE(SUM(cost), 0)").
			Where("medical_device_uuid IN ? AND performed_date >= ?", deviceIDs, startOfYear).
			Scan(&annualCost)

		stats.TotalLogsThisYear = int(totalLogs)
		stats.RepairsThisYear = int(repairs)
	}

	maintReport, err := s.GetMaintenanceReport(filters)
	if err == nil {
		for _, m := range maintReport {
			if m.MaintenanceStatus == "overdue" {
				stats.ScheduledTOOverdue++
			}
		}
	}

	return stats, round2(annualCost)
}

// GetEmployeeReport формирует отчёт по закреплённым приборам и нагрузке сотрудников.
func (s *ReportService) GetEmployeeReport(filters ReportFilters) ([]EmployeeReport, error) {
	type respRow struct {
		EmployeeID           uuid.UUID `gorm:"column:employee_id"`
		FullName             string    `gorm:"column:full_name"`
		Position             string    `gorm:"column:position"`
		DepartmentName       string    `gorm:"column:department_name"`
		QualificationCert    string    `gorm:"column:qualification_cert"`
		AssignedDevicesCount int       `gorm:"column:assigned_devices_count"`
		AssignedDevices      string    `gorm:"column:assigned_devices"`
	}

	var rows []respRow
	query := s.db.Table("v_devices_by_responsible").
		Select("employee_id, full_name, position, department_name, qualification_cert, assigned_devices_count, assigned_devices")
	if filters.DepartmentID != nil {
		query = query.Where("department_id = ?", *filters.DepartmentID)
	}
	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}

	results := make([]EmployeeReport, 0, len(rows))
	for _, r := range rows {
		var verCount, maintCount int64
		var lastDate *time.Time

		s.db.Model(&models.VerificationHistory{}).
			Where("verified_by_employee_uuid = ?", r.EmployeeID).
			Count(&verCount)

		s.db.Model(&models.MaintenanceLog{}).
			Where("performed_by_employee_uuid = ?", r.EmployeeID).
			Count(&maintCount)

		var lastVH models.VerificationHistory
		if err := s.db.Model(&models.VerificationHistory{}).
			Where("verified_by_employee_uuid = ?", r.EmployeeID).
			Order("verification_date DESC").
			First(&lastVH).Error; err == nil {
			d := lastVH.VerificationDate
			lastDate = &d
		}

		var lastML models.MaintenanceLog
		if err := s.db.Model(&models.MaintenanceLog{}).
			Where("performed_by_employee_uuid = ?", r.EmployeeID).
			Order("performed_date DESC").
			First(&lastML).Error; err == nil {
			if lastDate == nil || lastML.PerformedDate.After(*lastDate) {
				d := lastML.PerformedDate
				lastDate = &d
			}
		}

		results = append(results, EmployeeReport{
			EmployeeID:           r.EmployeeID,
			FullName:             r.FullName,
			Position:             r.Position,
			DepartmentName:       r.DepartmentName,
			QualificationCert:    r.QualificationCert,
			AssignedDevicesCount: r.AssignedDevicesCount,
			AssignedDevices:      r.AssignedDevices,
			VerificationsCount:   int(verCount),
			MaintenanceCount:     int(maintCount),
			LastActivityDate:     lastDate,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].AssignedDevicesCount > results[j].AssignedDevicesCount
	})

	return results, nil
}

// GetDepartmentReport формирует сводный отчёт по отделениям ЛПУ (местам установки).
func (s *ReportService) GetDepartmentReport(filters ReportFilters) ([]DepartmentReport, error) {
	var departments []models.Department
	query := s.db.Model(&models.Department{}).Order("name ASC")
	if filters.DepartmentID != nil {
		query = query.Where("id = ?", *filters.DepartmentID)
	}
	if err := query.Find(&departments).Error; err != nil {
		return nil, err
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endPeriod := today.AddDate(0, 0, 30)

	results := make([]DepartmentReport, 0, len(departments))
	for _, dept := range departments {
		deptID := dept.ID
		report := DepartmentReport{
			DepartmentID:    dept.ID,
			DepartmentName:  dept.Name,
			DepartmentCode:  dept.Code,
			Building:        dept.Building,
			DevicesByStatus: make(map[string]int),
		}

		devices, _ := s.fetchActiveDevices(ReportFilters{DepartmentID: &deptID}, false)
		report.DeviceCount = len(devices)

		deviceIDs := make([]uuid.UUID, 0, len(devices))
		deviceLabels := make([]string, 0, len(devices))
		for _, dev := range devices {
			deviceIDs = append(deviceIDs, dev.ID)
			deviceLabels = append(deviceLabels, fmt.Sprintf("%s (%s)", dev.ModelName, dev.InventoryNumber))
			report.TotalDeviceValue = round2(report.TotalDeviceValue + dev.Cost)
			report.DevicesByStatus[dev.CurrentStatus]++
		}
		if len(deviceLabels) > 0 {
			report.DevicesList = strings.Join(deviceLabels, ", ")
		} else {
			report.DevicesList = "—"
		}

		var empCount int64
		s.db.Model(&models.Employee{}).
			Where("department_uuid = ? AND status = ?", dept.ID, "active").
			Count(&empCount)
		report.EmployeeCount = int(empCount)

		if len(deviceIDs) > 0 {
			var maintCost float64
			s.db.Model(&models.MaintenanceLog{}).
				Select("COALESCE(SUM(cost), 0)").
				Where("medical_device_uuid IN ?", deviceIDs).
				Scan(&maintCost)
			report.TotalMaintenanceCost = round2(maintCost)
		}

		verifications, _ := s.GetVerificationsDueInPeriod(
			today.AddDate(-5, 0, 0),
			endPeriod,
			ReportFilters{DepartmentID: &deptID},
		)
		for _, v := range verifications {
			if v.DaysRemaining < 0 {
				report.OverdueVerifications++
			} else {
				report.UpcomingVerifications++
			}
		}

		results = append(results, report)
	}

	return results, nil
}

func calculateDueStatus(daysRemaining int) string {
	switch {
	case daysRemaining < 0:
		return "overdue"
	case daysRemaining <= 14:
		return "due_soon"
	default:
		return "ok"
	}
}

func buildFullName(lastName, firstName, middleName string) string {
	name := lastName
	if firstName != "" {
		name += " " + firstName
	}
	if middleName != "" {
		name += " " + middleName
	}
	return name
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
