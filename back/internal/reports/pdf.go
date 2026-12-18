package reports

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

type pdfColumn struct {
	Header string
	Width  float64
	Align  string
}

func findFontPair() (string, string, error) {
	candidates := [][2]string{
		{"/usr/share/fonts/dejavu/DejaVuSans.ttf", "/usr/share/fonts/dejavu/DejaVuSans-Bold.ttf"},
		{"/usr/share/fonts/ttf-dejavu/DejaVuSans.ttf", "/usr/share/fonts/ttf-dejavu/DejaVuSans-Bold.ttf"},
		{"C:\\Windows\\Fonts\\arial.ttf", "C:\\Windows\\Fonts\\arialbd.ttf"},
	}
	for _, pair := range candidates {
		if _, err1 := os.Stat(pair[0]); err1 == nil {
			if _, err2 := os.Stat(pair[1]); err2 == nil {
				return pair[0], pair[1], nil
			}
			return pair[0], pair[0], nil
		}
	}
	return "", "", fmt.Errorf("UTF-8 TTF font not found for PDF generation")
}

func renderPDFTable(title string, subtitle string, cols []pdfColumn, rows [][]string, summaryLine string) ([]byte, error) {
	regularFont, boldFont, err := findFontPair()
	if err != nil {
		return nil, err
	}

	fontDir := filepath.Dir(regularFont)
	pdf := fpdf.New("L", "mm", "A4", fontDir)
	pdf.SetMargins(10, 12, 10)
	pdf.SetAutoPageBreak(false, 12)
	pdf.AddUTF8Font("Custom", "", filepath.Base(regularFont))
	pdf.AddUTF8Font("Custom", "B", filepath.Base(boldFont))
	if pdf.Err() {
		return nil, fmt.Errorf("PDF font error: %w", pdf.Error())
	}

	pdf.SetFooterFunc(func() {
		pdf.SetY(-10)
		pdf.SetFont("Custom", "", 8)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(0, 6, fmt.Sprintf("MedMeasureCALS — Страница %d", pdf.PageNo()), "", 0, "R", false, 0, "")
	})

	drawHeader := func() {
		pdf.SetFont("Custom", "B", 13)
		pdf.SetTextColor(15, 23, 42)
		pdf.CellFormat(0, 7, "ГБУЗ «Самарская клиническая больница» — Система MedMeasureCALS", "", 1, "L", false, 0, "")
		pdf.SetFont("Custom", "B", 11)
		pdf.SetTextColor(30, 58, 138)
		pdf.CellFormat(0, 6, title, "", 1, "L", false, 0, "")
		pdf.SetFont("Custom", "", 8.5)
		pdf.SetTextColor(71, 85, 105)
		meta := fmt.Sprintf("Дата формирования: %s", time.Now().Format("02.01.2006 15:04"))
		if subtitle != "" {
			meta += "   |   " + subtitle
		}
		pdf.CellFormat(0, 5, meta, "", 1, "L", false, 0, "")
		pdf.Ln(2)
	}

	drawTableHeader := func() {
		pdf.SetFillColor(30, 58, 138)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetDrawColor(203, 213, 225)
		pdf.SetFont("Custom", "B", 8)

		lineHeight := 4.5
		maxLines := 1
		for _, col := range cols {
			lines := pdf.SplitText(col.Header, col.Width-2)
			if len(lines) > maxLines {
				maxLines = len(lines)
			}
		}
		headerHeight := float64(maxLines)*lineHeight + 2.5

		x := pdf.GetX()
		y := pdf.GetY()
		for _, col := range cols {
			pdf.Rect(x, y, col.Width, headerHeight, "FD")
			pdf.SetXY(x+1, y+1.2)
			pdf.MultiCell(col.Width-2, lineHeight, col.Header, "", "C", false)
			x += col.Width
		}
		pdf.SetXY(10, y+headerHeight)
	}

	pdf.AddPage()
	drawHeader()
	drawTableHeader()

	lineHeight := 4.2
	pageBottom := 195.0

	for rowIdx, row := range rows {
		pdf.SetFont("Custom", "", 8)
		maxLines := 1
		for i, col := range cols {
			text := ""
			if i < len(row) {
				text = row[i]
			}
			lines := pdf.SplitText(text, col.Width-2)
			if len(lines) > maxLines {
				maxLines = len(lines)
			}
		}
		rowHeight := float64(maxLines)*lineHeight + 2.2

		if pdf.GetY()+rowHeight > pageBottom {
			pdf.AddPage()
			drawTableHeader()
			pdf.SetFont("Custom", "", 8)
		}

		if rowIdx%2 == 0 {
			pdf.SetFillColor(255, 255, 255)
		} else {
			pdf.SetFillColor(248, 250, 252)
		}
		pdf.SetTextColor(15, 23, 42)
		pdf.SetDrawColor(203, 213, 225)

		x := 10.0
		y := pdf.GetY()
		for i, col := range cols {
			text := ""
			if i < len(row) {
				text = row[i]
			}
			align := col.Align
			if align == "" {
				align = "L"
			}
			pdf.Rect(x, y, col.Width, rowHeight, "FD")
			pdf.SetXY(x+1, y+1.1)
			pdf.MultiCell(col.Width-2, lineHeight, text, "", align, false)
			x += col.Width
		}
		pdf.SetXY(10, y+rowHeight)
	}

	if summaryLine != "" {
		if pdf.GetY()+10 > pageBottom {
			pdf.AddPage()
		}
		pdf.Ln(3)
		pdf.SetFont("Custom", "B", 9)
		pdf.SetTextColor(15, 23, 42)
		pdf.MultiCell(277, 5.5, summaryLine, "", "L", false)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GenerateReportPDF формирует PDF-документ для указанного типа отчёта.
func (s *ReportService) GenerateReportPDF(reportType string, filters ReportFilters) ([]byte, string, error) {
	switch reportType {
	case "operating-time":
		data, err := s.GetOperatingTimeReport(filters)
		if err != nil {
			return nil, "", err
		}
		cols := []pdfColumn{
			{Header: "Инв. №", Width: 24},
			{Header: "Модель", Width: 45},
			{Header: "Тип мед. СИ", Width: 56},
			{Header: "Отделение ЛПУ", Width: 58},
			{Header: "Сессий", Width: 18, Align: "R"},
			{Header: "Наработка (ч)", Width: 26, Align: "R"},
			{Header: "Первая запись", Width: 25, Align: "C"},
			{Header: "Посл. запись", Width: 25, Align: "C"},
		}
		rows := make([][]string, 0, len(data))
		totalHours := 0.0
		totalSessions := 0
		for _, r := range data {
			totalHours += r.TotalHours
			totalSessions += r.SessionsCount
			rows = append(rows, []string{
				r.InventoryNumber,
				r.ModelName,
				r.DeviceTypeName,
				r.DepartmentName,
				fmt.Sprintf("%d", r.SessionsCount),
				fmt.Sprintf("%.2f", r.TotalHours),
				fmtPtrDate(r.FirstRecordDate),
				fmtPtrDate(r.LastRecordDate),
			})
		}
		summary := fmt.Sprintf("Всего приборов: %d   |   Всего рабочих сессий: %d   |   Суммарная наработка: %.2f ч.", len(data), totalSessions, totalHours)
		b, err := renderPDFTable("Отчёт № 1. Учёт времени наработки медицинской измерительной техники", "", cols, rows, summary)
		return b, "operating-time", err

	case "verifications-month", "verifications-period":
		var data []VerificationDueReport
		var err error
		title := "Отчёт № 2. Остаточный ресурс до поверки (текущий месяц и просроченные)"
		if reportType == "verifications-period" {
			now := time.Now()
			from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
			to := from.AddDate(0, 3, 0)
			if filters.DateFrom != nil {
				from = *filters.DateFrom
			}
			if filters.DateTo != nil {
				to = *filters.DateTo
			}
			title = fmt.Sprintf("График метрологических поверок за период (%s — %s)", from.Format("02.01.2006"), to.Format("02.01.2006"))
			data, err = s.GetVerificationsDueInPeriod(from, to, filters)
		} else {
			data, err = s.GetVerificationsDueThisMonth(filters)
		}
		if err != nil {
			return nil, "", err
		}
		cols := []pdfColumn{
			{Header: "Инв. №", Width: 23},
			{Header: "Модель", Width: 36},
			{Header: "Тип СИ", Width: 45},
			{Header: "Госреестр", Width: 22},
			{Header: "Отделение", Width: 48},
			{Header: "Посл. поверка", Width: 24, Align: "C"},
			{Header: "След. поверка", Width: 24, Align: "C"},
			{Header: "Осталось", Width: 22, Align: "R"},
			{Header: "Статус", Width: 33},
		}
		rows := make([][]string, 0, len(data))
		overdue := 0
		for _, r := range data {
			st := "По плану"
			if r.Status == "overdue" {
				st = "Просрочена"
				overdue++
			} else if r.Status == "due_soon" {
				st = "Срочно"
			}
			rows = append(rows, []string{
				r.InventoryNumber,
				r.ModelName,
				r.DeviceTypeName,
				r.GosreestrNumber,
				r.DepartmentName,
				r.LastVerification.Format("02.01.2006"),
				r.NextVerification.Format("02.01.2006"),
				fmt.Sprintf("%d дн.", r.DaysRemaining),
				st,
			})
		}
		summary := fmt.Sprintf("Всего приборов в графике: %d   |   Просроченных поверок: %d", len(data), overdue)
		b, err := renderPDFTable(title, "", cols, rows, summary)
		return b, reportType, err

	case "depreciation":
		data, err := s.GetDepreciationReport(filters)
		if err != nil {
			return nil, "", err
		}
		cols := []pdfColumn{
			{Header: "Инв. №", Width: 23},
			{Header: "Модель", Width: 38},
			{Header: "Отделение", Width: 48},
			{Header: "Ввод", Width: 22, Align: "C"},
			{Header: "Баланс. ст-ть", Width: 30, Align: "R"},
			{Header: "Срок", Width: 15, Align: "R"},
			{Header: "Аморт./мес", Width: 26, Align: "R"},
			{Header: "Накопл. износ", Width: 29, Align: "R"},
			{Header: "Остат. ст-ть", Width: 29, Align: "R"},
			{Header: "Износ", Width: 17, Align: "R"},
		}
		rows := make([][]string, 0, len(data))
		var orig, acc, res float64
		for _, r := range data {
			orig += r.OriginalCost
			acc += r.AccumulatedDepr
			res += r.ResidualValue
			rows = append(rows, []string{
				r.InventoryNumber,
				r.ModelName,
				r.DepartmentName,
				r.PurchaseDate.Format("02.01.2006"),
				fmtMoney(r.OriginalCost),
				fmt.Sprintf("%d л.", r.LifespanYears),
				fmtMoney(r.MonthlyDepreciation),
				fmtMoney(r.AccumulatedDepr),
				fmtMoney(r.ResidualValue),
				fmt.Sprintf("%.1f%%", r.DepreciationPercent),
			})
		}
		summary := fmt.Sprintf("Приборов: %d   |   Балансовая: %s   |   Накоплено износа: %s   |   Остаточная: %s", len(data), fmtMoney(orig), fmtMoney(acc), fmtMoney(res))
		b, err := renderPDFTable("Отчёт № 3. Расчёт линейной амортизации медицинской техники", "", cols, rows, summary)
		return b, "depreciation", err

	case "device-groups":
		data, err := s.GetDeviceGroupsReport(filters)
		if err != nil {
			return nil, "", err
		}
		cols := []pdfColumn{
			{Header: "Тип (группа) мед. СИ", Width: 62},
			{Header: "Госреестр", Width: 24},
			{Header: "Риск", Width: 16, Align: "C"},
			{Header: "МПИ", Width: 18, Align: "R"},
			{Header: "Кол-во", Width: 18, Align: "R"},
			{Header: "Стоимость", Width: 32, Align: "R"},
			{Header: "Закреплённые приборы", Width: 107},
		}
		rows := make([][]string, 0, len(data))
		totalCnt := 0
		totalVal := 0.0
		for _, r := range data {
			totalCnt += r.DeviceCount
			totalVal += r.TotalValue
			rows = append(rows, []string{
				r.TypeName,
				r.GosreestrNumber,
				r.RiskClass,
				fmt.Sprintf("%d мес.", r.VerificationIntervalMonths),
				fmt.Sprintf("%d", r.DeviceCount),
				fmtMoney(r.TotalValue),
				r.DevicesList,
			})
		}
		summary := fmt.Sprintf("Групп СИ: %d   |   Всего приборов: %d   |   Суммарная стоимость: %s", len(data), totalCnt, fmtMoney(totalVal))
		b, err := renderPDFTable("Отчёт № 4. Приборы по группам (типам средств измерений)", "", cols, rows, summary)
		return b, "device-groups", err

	case "departments":
		data, err := s.GetDepartmentReport(filters)
		if err != nil {
			return nil, "", err
		}
		cols := []pdfColumn{
			{Header: "Код", Width: 22},
			{Header: "Отделение ЛПУ", Width: 56},
			{Header: "Корпус", Width: 44},
			{Header: "Приб.", Width: 15, Align: "R"},
			{Header: "Стоимость парка", Width: 30, Align: "R"},
			{Header: "Проср.", Width: 16, Align: "R"},
			{Header: "Приборы отделения", Width: 94},
		}
		rows := make([][]string, 0, len(data))
		totalDev := 0
		totalVal := 0.0
		for _, r := range data {
			totalDev += r.DeviceCount
			totalVal += r.TotalDeviceValue
			rows = append(rows, []string{
				r.DepartmentCode,
				r.DepartmentName,
				r.Building,
				fmt.Sprintf("%d", r.DeviceCount),
				fmtMoney(r.TotalDeviceValue),
				fmt.Sprintf("%d", r.OverdueVerifications),
				r.DevicesList,
			})
		}
		summary := fmt.Sprintf("Отделений: %d   |   Приборов: %d   |   Общая стоимость: %s", len(data), totalDev, fmtMoney(totalVal))
		b, err := renderPDFTable("Отчёт № 5. Приборы по местам установки (отделениям ЛПУ)", "", cols, rows, summary)
		return b, "departments", err

	case "specifications":
		data, err := s.GetSpecificationsReport(filters)
		if err != nil {
			return nil, "", err
		}
		cols := []pdfColumn{
			{Header: "Инв. №", Width: 22},
			{Header: "Модель", Width: 36},
			{Header: "Производитель", Width: 42},
			{Header: "РУ Росздрав.", Width: 30},
			{Header: "Госреестр", Width: 21},
			{Header: "Диапазон измерений", Width: 54},
			{Header: "Кл. т.", Width: 14, Align: "R"},
			{Header: "Ед. изм.", Width: 24},
			{Header: "Отделение", Width: 34},
		}
		rows := make([][]string, 0, len(data))
		for _, r := range data {
			rows = append(rows, []string{
				r.InventoryNumber,
				r.ModelName,
				r.Manufacturer,
				r.RegCertificate,
				r.GosreestrNumber,
				r.MeasurementRange,
				fmt.Sprintf("%g", r.AccuracyClass),
				r.MeasurableUnits,
				r.DepartmentName,
			})
		}
		summary := fmt.Sprintf("Всего приборов в реестре характеристик: %d", len(data))
		b, err := renderPDFTable("Отчёт № 6. Технические и метрологические характеристики приборов", "", cols, rows, summary)
		return b, "specifications", err

	case "employees":
		data, err := s.GetEmployeeReport(filters)
		if err != nil {
			return nil, "", err
		}
		cols := []pdfColumn{
			{Header: "ФИО сотрудника", Width: 50},
			{Header: "Должность", Width: 46},
			{Header: "Отделение", Width: 50},
			{Header: "Приб.", Width: 14, Align: "R"},
			{Header: "Поверки", Width: 18, Align: "R"},
			{Header: "ТО", Width: 14, Align: "R"},
			{Header: "Закреплённые приборы", Width: 85},
		}
		rows := make([][]string, 0, len(data))
		for _, r := range data {
			rows = append(rows, []string{
				r.FullName,
				r.Position,
				r.DepartmentName,
				fmt.Sprintf("%d", r.AssignedDevicesCount),
				fmt.Sprintf("%d", r.VerificationsCount),
				fmt.Sprintf("%d", r.MaintenanceCount),
				r.AssignedDevices,
			})
		}
		summary := fmt.Sprintf("Всего активных сотрудников: %d", len(data))
		b, err := renderPDFTable("Отчёт № 7. Приборы по закреплённым ответственным лицам", "", cols, rows, summary)
		return b, "employees", err

	case "in-verification":
		data, err := s.GetInVerificationReport(filters)
		if err != nil {
			return nil, "", err
		}
		cols := []pdfColumn{
			{Header: "Инв. №", Width: 24},
			{Header: "Заводской №", Width: 34},
			{Header: "Модель", Width: 40},
			{Header: "Тип мед. СИ", Width: 52},
			{Header: "Госреестр", Width: 22},
			{Header: "Отделение / место", Width: 46},
			{Header: "Ответственный", Width: 37},
			{Header: "Посл. поверка", Width: 22, Align: "C"},
		}
		rows := make([][]string, 0, len(data))
		for _, r := range data {
			place := r.DepartmentName
			if r.RoomNumber != "" {
				place += " (" + r.RoomNumber + ")"
			}
			rows = append(rows, []string{
				r.InventoryNumber,
				r.SerialNumber,
				r.ModelName,
				r.DeviceTypeName,
				r.GosreestrNumber,
				place,
				r.ResponsiblePerson,
				fmtPtrDate(r.LastVerificationDate),
			})
		}
		summary := fmt.Sprintf("Приборов, находящихся в процессе поверки: %d", len(data))
		b, err := renderPDFTable("Отчёт № 8. Медицинские приборы, находящиеся на поверке", "", cols, rows, summary)
		return b, "in-verification", err

	case "maintenance":
		data, err := s.GetMaintenanceReport(filters)
		if err != nil {
			return nil, "", err
		}
		cols := []pdfColumn{
			{Header: "Инв. №", Width: 23},
			{Header: "Модель", Width: 40},
			{Header: "Отделение", Width: 54},
			{Header: "Период", Width: 20, Align: "R"},
			{Header: "Работ", Width: 16, Align: "R"},
			{Header: "Рем.", Width: 15, Align: "R"},
			{Header: "Затраты", Width: 30, Align: "R"},
			{Header: "Посл. ТО", Width: 24, Align: "C"},
			{Header: "След. ТО", Width: 24, Align: "C"},
			{Header: "Статус", Width: 31},
		}
		rows := make([][]string, 0, len(data))
		totalCost := 0.0
		for _, r := range data {
			totalCost += r.TotalCost
			st := "По плану"
			if r.MaintenanceStatus == "overdue" {
				st = "Просрочено"
			} else if r.MaintenanceStatus == "due_soon" {
				st = "Скоро"
			}
			rows = append(rows, []string{
				r.InventoryNumber,
				r.ModelName,
				r.DepartmentName,
				fmt.Sprintf("%d мес.", r.MaintenanceIntervalMonths),
				fmt.Sprintf("%d", r.TotalWorks),
				fmt.Sprintf("%d", r.RepairsCount),
				fmtMoney(r.TotalCost),
				fmtPtrDate(r.LastMaintenanceDate),
				r.NextMaintenanceDate.Format("02.01.2006"),
				st,
			})
		}
		summary := fmt.Sprintf("Всего приборов: %d   |   Суммарные затраты на ТО и ремонты: %s", len(data), fmtMoney(totalCost))
		b, err := renderPDFTable("Отчёт по техническому обслуживанию и ремонтам", "", cols, rows, summary)
		return b, "maintenance", err

	default:
		return nil, "", fmt.Errorf("неизвестный тип отчёта: %s", strings.TrimSpace(reportType))
	}
}

func fmtPtrDate(t *time.Time) string {
	if t == nil {
		return "—"
	}
	return t.Format("02.01.2006")
}

func fmtMoney(v float64) string {
	return fmt.Sprintf("%.2f ₽", v)
}
