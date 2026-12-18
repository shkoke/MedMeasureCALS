package reports

import (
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
// GET /reports/verifications/this-month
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

// GetVerificationsDueInPeriod — приборы для поверки за период (по умолчанию от начала месяца + 90 дней).
// GET /reports/verifications/period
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
// GET /reports/depreciation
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
// GET /reports/maintenance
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

// GetDeviceSummary — сводный CALS-отчёт.
// GET /reports/devices/summary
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

// GetEmployeeReport — отчёт по сотрудникам.
// GET /reports/employees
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

// GetDepartmentReport — отчёт по отделениям ЛПУ.
// GET /reports/departments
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

// RegisterRoutes регистрирует все эндпоинты аналитических отчётов.
func (h *ReportHandler) RegisterRoutes(e *echo.Echo) {
	r := e.Group("/reports")

	r.GET("/verifications/this-month", h.GetVerificationsDueThisMonth)
	r.GET("/verifications/period", h.GetVerificationsDueInPeriod)
	r.GET("/depreciation", h.GetDepreciationReport)
	r.GET("/maintenance", h.GetMaintenanceReport)
	r.GET("/devices/summary", h.GetDeviceSummary)
	r.GET("/employees", h.GetEmployeeReport)
	r.GET("/departments", h.GetDepartmentReport)
}
