package reports

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type ReportHandler struct {
	service ReportService
}

func NewReportHandler(service ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

func parseFilters(c echo.Context) ReportFilters {
	var filters ReportFilters

	if deptID := c.QueryParam("department_id"); deptID != "" {
		if id, err := uuid.Parse(deptID); err == nil {
			filters.DepartmentID = &id
		}
	}

	typeID := c.QueryParam("device_type_id")
	if typeID == "" {
		typeID = c.QueryParam("equipment_type")
	}
	if typeID != "" {
		if id, err := uuid.Parse(typeID); err == nil {
			filters.DeviceTypeID = &id
		}
	}

	if dateFrom := c.QueryParam("date_from"); dateFrom != "" {
		if t, err := time.Parse("2006-01-02", dateFrom); err == nil {
			filters.DateFrom = &t
		}
	}

	if dateTo := c.QueryParam("date_to"); dateTo != "" {
		if t, err := time.Parse("2006-01-02", dateTo); err == nil {
			tEnd := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			filters.DateTo = &tEnd
		}
	}

	if status := c.QueryParam("status"); status != "" {
		filters.Status = &status
	}

	return filters
}

// GetVerificationsDueThisMonth — приборы для поверки в этом месяце и просроченные.
func (h *ReportHandler) GetVerificationsDueThisMonth(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetVerificationsDueThisMonth(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"total":        len(result),
		"generated_at": time.Now(),
	})
}

// GetVerificationsDueInPeriod — приборы для поверки за период.
func (h *ReportHandler) GetVerificationsDueInPeriod(c echo.Context) error {
	filters := parseFilters(c)

	now := time.Now()
	from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	to := from.AddDate(0, 3, 0)
	if filters.DateFrom != nil {
		from = *filters.DateFrom
	}
	if filters.DateTo != nil {
		to = *filters.DateTo
	}

	result, err := h.service.GetVerificationsDueInPeriod(from, to, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  result,
		"total": len(result),
		"period": map[string]interface{}{
			"from": from,
			"to":   to,
		},
		"generated_at": time.Now(),
	})
}

// GetDepreciationReport — отчёт по линейной амортизации медицинской техники.
func (h *ReportHandler) GetDepreciationReport(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetDepreciationReport(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	var totals struct {
		TotalOriginalCost    float64 `json:"total_original_cost"`
		TotalResidualValue   float64 `json:"total_residual_value"`
		TotalAccumulatedDepr float64 `json:"total_accumulated_depr"`
		TotalMonthlyDepr     float64 `json:"total_monthly_depr"`
	}
	for _, r := range result {
		totals.TotalOriginalCost += r.OriginalCost
		totals.TotalResidualValue += r.ResidualValue
		totals.TotalAccumulatedDepr += r.AccumulatedDepr
		totals.TotalMonthlyDepr += r.MonthlyDepreciation
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"total":        len(result),
		"totals":       totals,
		"generated_at": time.Now(),
	})
}

// GetMaintenanceReport — отчёт по ТО, калибровке и ремонтам.
func (h *ReportHandler) GetMaintenanceReport(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetMaintenanceReport(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	var totals struct {
		TotalMaintenanceCost float64 `json:"total_maintenance_cost"`
		TotalRepairs         int     `json:"total_repairs"`
		OverdueTOCount       int     `json:"overdue_to_count"`
	}
	for _, r := range result {
		totals.TotalMaintenanceCost += r.TotalCost
		totals.TotalRepairs += r.RepairsCount
		if r.MaintenanceStatus == "overdue" {
			totals.OverdueTOCount++
		}
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"total":        len(result),
		"totals":       totals,
		"generated_at": time.Now(),
	})
}

// GetOperatingTimeReport — отчёт по времени наработки приборов (из v_devices_operating_time).
func (h *ReportHandler) GetOperatingTimeReport(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetOperatingTimeReport(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	var totals struct {
		TotalHours    float64 `json:"total_hours"`
		TotalSessions int     `json:"total_sessions"`
		AvgHours      float64 `json:"avg_hours"`
	}
	for _, r := range result {
		totals.TotalHours += r.TotalHours
		totals.TotalSessions += r.SessionsCount
	}
	if len(result) > 0 {
		totals.AvgHours = round2(totals.TotalHours / float64(len(result)))
	}
	totals.TotalHours = round2(totals.TotalHours)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"total":        len(result),
		"totals":       totals,
		"generated_at": time.Now(),
	})
}

// GetDeviceGroupsReport — отчёт по группам (типам) мед. СИ.
func (h *ReportHandler) GetDeviceGroupsReport(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetDeviceGroupsReport(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"total":        len(result),
		"generated_at": time.Now(),
	})
}

// GetSpecificationsReport — отчёт по техническим характеристикам приборов (из v_devices_specifications).
func (h *ReportHandler) GetSpecificationsReport(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetSpecificationsReport(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"total":        len(result),
		"generated_at": time.Now(),
	})
}

// GetInVerificationReport — отчёт по приборам, находящимся на поверке (из v_devices_in_verification).
func (h *ReportHandler) GetInVerificationReport(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetInVerificationReport(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"total":        len(result),
		"generated_at": time.Now(),
	})
}

// GetDeviceSummary — сводный CALS-отчёт.
func (h *ReportHandler) GetDeviceSummary(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetDeviceSummary(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"generated_at": time.Now(),
	})
}

// GetEmployeeReport — отчёт по закреплённым приборам и нагрузке сотрудников.
func (h *ReportHandler) GetEmployeeReport(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetEmployeeReport(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"total":        len(result),
		"generated_at": time.Now(),
	})
}

// GetDepartmentReport — отчёт по отделениям ЛПУ (местам установки).
func (h *ReportHandler) GetDepartmentReport(c echo.Context) error {
	filters := parseFilters(c)
	result, err := h.service.GetDepartmentReport(filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":         result,
		"total":        len(result),
		"generated_at": time.Now(),
	})
}

// DownloadReportPDF — генерирует и отдаёт отчёт в формате PDF.
// GET /reports/pdf/:type
func (h *ReportHandler) DownloadReportPDF(c echo.Context) error {
	reportType := c.Param("type")
	filters := parseFilters(c)

	pdfBytes, slug, err := h.service.GenerateReportPDF(reportType, filters)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	filename := fmt.Sprintf("medcals_%s_%s.pdf", slug, time.Now().Format("2006-01-02"))
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Response().Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
	return c.Blob(http.StatusOK, "application/pdf", pdfBytes)
}

// RegisterRoutes регистрирует все эндпоинты аналитических отчётов.
func (h *ReportHandler) RegisterRoutes(e *echo.Echo) {
	r := e.Group("/reports")

	r.GET("/verifications/this-month", h.GetVerificationsDueThisMonth)
	r.GET("/verifications/period", h.GetVerificationsDueInPeriod)
	r.GET("/depreciation", h.GetDepreciationReport)
	r.GET("/maintenance", h.GetMaintenanceReport)
	r.GET("/operating-time", h.GetOperatingTimeReport)
	r.GET("/device-groups", h.GetDeviceGroupsReport)
	r.GET("/specifications", h.GetSpecificationsReport)
	r.GET("/in-verification", h.GetInVerificationReport)
	r.GET("/devices/summary", h.GetDeviceSummary)
	r.GET("/employees", h.GetEmployeeReport)
	r.GET("/departments", h.GetDepartmentReport)
	r.GET("/pdf/:type", h.DownloadReportPDF)
}
