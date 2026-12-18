package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

var dateOnlyRegexp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// GenericListHandler обрабатывает запросы getList и getMany с автоматическим Preload, поиском и фильтрацией.
func GenericListHandler[T any](db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var items []T
		model := new(T)

		query := applyPreloads[T](db.Model(model))

		ids := c.QueryParams()["id"]
		if len(ids) > 0 {
			if err := query.Where("id IN ?", ids).Find(&items).Error; err != nil {
				return c.JSON(http.StatusInternalServerError, echo.Map{"error": "DB error"})
			}
			return c.JSON(http.StatusOK, echo.Map{"data": items})
		}

		q := strings.TrimSpace(c.QueryParam("q"))
		if q != "" {
			query = applyGlobalSearch[T](query, q)
		}

		validCols := getModelColumns[T]()
		for key, vals := range c.QueryParams() {
			if len(vals) == 0 || vals[0] == "" {
				continue
			}
			if key == "_start" || key == "_end" || key == "_sort" || key == "_order" ||
				key == "q" || key == "id" || key == "_page" || key == "_perPage" {
				continue
			}
			if validCols[key] {
				query = query.Where(fmt.Sprintf("%s = ?", key), vals[0])
			}
		}

		_sort := c.QueryParam("_sort")
		_order := strings.ToUpper(c.QueryParam("_order"))
		if _sort != "" && validCols[_sort] {
			if _order != "DESC" {
				_order = "ASC"
			}
			query = query.Order(fmt.Sprintf("%s %s", _sort, _order))
		} else {
			query = query.Order("created_at DESC, id ASC")
		}

		var total int64
		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Count error"})
		}

		offset, limit := parsePagination(c)

		if err := query.Limit(limit).Offset(offset).Find(&items).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Fetch error"})
		}

		setPaginationHeaders(c, offset, limit, total)
		return c.JSON(http.StatusOK, items)
	}
}

// GenericGetHandler возвращает одну запись по UUID с загруженными связями.
func GenericGetHandler[T any](db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")
		var item T

		query := applyPreloads[T](db)
		if err := query.First(&item, "id = ?", id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.JSON(http.StatusNotFound, echo.Map{"error": "Запись не найдена"})
			}
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Ошибка базы данных"})
		}
		return c.JSON(http.StatusOK, item)
	}
}

// GenericPostHandler создаёт новую запись (нормализуя даты и защищая служебные поля) и возвращает её со связями.
func GenericPostHandler[T any](db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		bodyBytes, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Не удалось прочитать тело запроса"})
		}

		var raw map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &raw); err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Некорректный JSON"})
		}

		normalizeInputMap[T](raw, true)

		normalizedBytes, err := json.Marshal(raw)
		if err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Ошибка обработки полей"})
		}

		var item T
		dec := json.NewDecoder(bytes.NewReader(normalizedBytes))
		if err := dec.Decode(&item); err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": fmt.Sprintf("Ошибка формата данных: %v", err)})
		}

		if err := db.Create(&item).Error; err != nil {
			return handleDBError(c, err)
		}

		val := reflect.ValueOf(item)
		if val.Kind() == reflect.Ptr {
			val = val.Elem()
		}
		idField := val.FieldByName("ID")
		if idField.IsValid() {
			var reloadedItem T
			if err := applyPreloads[T](db).First(&reloadedItem, "id = ?", idField.Interface()).Error; err == nil {
				return c.JSON(http.StatusCreated, reloadedItem)
			}
		}

		return c.JSON(http.StatusCreated, item)
	}
}

// GenericPatchHandler обновляет запись, защищая BaseModel и фильтруя вложенные ассоциации.
func GenericPatchHandler[T any](db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")

		var input map[string]interface{}
		if err := json.NewDecoder(c.Request().Body).Decode(&input); err != nil {
			return c.JSON(http.StatusBadRequest, echo.Map{"error": "Некорректный JSON"})
		}

		normalizeInputMap[T](input, true)
		convertArrayFields(input)

		var existing T
		if err := db.First(&existing, "id = ?", id).Error; err != nil {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "Запись не найдена"})
		}

		if len(input) > 0 {
			if err := db.Model(&existing).Updates(input).Error; err != nil {
				return handleDBError(c, err)
			}
		}

		var reloadedItem T
		applyPreloads[T](db).First(&reloadedItem, "id = ?", id)
		return c.JSON(http.StatusOK, reloadedItem)
	}
}

// GenericDeleteHandler выполняет мягкое удаление записи (soft delete).
func GenericDeleteHandler[T any](db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")

		result := db.Where("id = ?", id).Delete(new(T))
		if result.Error != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Ошибка удаления записи"})
		}
		if result.RowsAffected == 0 {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "Запись не найдена"})
		}
		return c.JSON(http.StatusOK, echo.Map{"id": id})
	}
}

func parsePagination(c echo.Context) (int, int) {
	offset := 0
	limit := 10

	_startStr := c.QueryParam("_start")
	_endStr := c.QueryParam("_end")
	if _startStr != "" && _endStr != "" {
		_start, err1 := strconv.Atoi(_startStr)
		_end, err2 := strconv.Atoi(_endStr)
		if err1 == nil && err2 == nil && _end > _start && _start >= 0 {
			offset = _start
			limit = _end - _start
		}
	} else if _pageStr := c.QueryParam("_page"); _pageStr != "" {
		page, _ := strconv.Atoi(_pageStr)
		perPage, _ := strconv.Atoi(c.QueryParam("_perPage"))
		if perPage <= 0 {
			perPage = 10
		}
		if page <= 0 {
			page = 1
		}
		offset = (page - 1) * perPage
		limit = perPage
	}

	if limit <= 0 || limit > 500 {
		limit = 100
	}
	return offset, limit
}

// normalizeInputMap очищает служебные поля, вложенные объекты и приводит даты YYYY-MM-DD к RFC3339.
func normalizeInputMap[T any](input map[string]interface{}, filterToModelCols bool) {
	protected := []string{"id", "ID", "created_at", "CreatedAt", "updated_at", "UpdatedAt", "deleted_at", "DeletedAt"}
	for _, key := range protected {
		delete(input, key)
	}

	validCols := getModelColumns[T]()
	for key, val := range input {
		if filterToModelCols && !validCols[key] {
			delete(input, key)
			continue
		}
		if _, isObj := val.(map[string]interface{}); isObj {
			delete(input, key)
			continue
		}
		if strVal, ok := val.(string); ok {
			trimmed := strings.TrimSpace(strVal)
			if trimmed == "" {
				if strings.HasSuffix(key, "_date") || strings.HasSuffix(key, "_uuid") {
					input[key] = nil
				}
				continue
			}
			if dateOnlyRegexp.MatchString(trimmed) {
				if _, err := time.Parse("2006-01-02", trimmed); err == nil {
					input[key] = trimmed + "T00:00:00Z"
				}
			}
		}
	}
}

func convertArrayFields(input map[string]interface{}) {
	for key, value := range input {
		if arr, ok := value.([]interface{}); ok {
			strArr := make(pq.StringArray, len(arr))
			for i, v := range arr {
				if str, ok := v.(string); ok {
					strArr[i] = str
				} else {
					strArr[i] = fmt.Sprintf("%v", v)
				}
			}
			input[key] = strArr
		}
	}
}

// applyPreloads автоматически предзагружает вложенные связи до 2 уровней глубины.
func applyPreloads[T any](db *gorm.DB) *gorm.DB {
	var model T
	for _, path := range collectPreloadPaths(reflect.TypeOf(model), "", 2) {
		db = db.Preload(path)
	}
	return db
}

func collectPreloadPaths(t reflect.Type, prefix string, depth int) []string {
	if depth <= 0 {
		return nil
	}
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}

	var paths []string
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.PkgPath != "" || field.Anonymous {
			continue
		}

		targetType := field.Type
		if targetType.Kind() == reflect.Slice {
			targetType = targetType.Elem()
		}
		if targetType.Kind() == reflect.Ptr {
			targetType = targetType.Elem()
		}

		if targetType.Kind() != reflect.Struct {
			continue
		}
		if targetType.PkgPath() == "time" || strings.Contains(strings.ToLower(targetType.PkgPath()), "uuid") {
			continue
		}

		gormTag := field.Tag.Get("gorm")
		if gormTag == "-" || strings.Contains(strings.ToLower(gormTag), "embedded") {
			continue
		}

		currentPath := field.Name
		if prefix != "" {
			currentPath = prefix + "." + field.Name
		}
		paths = append(paths, currentPath)

		nested := collectPreloadPaths(targetType, currentPath, depth-1)
		paths = append(paths, nested...)
	}
	return paths
}

func setPaginationHeaders(c echo.Context, offset, limit int, total int64) {
	c.Response().Header().Set("X-Total-Count", strconv.FormatInt(total, 10))
	end := offset + limit
	if end > int(total) {
		end = int(total)
	}
	if end < offset {
		end = offset
	}
	contentRange := fmt.Sprintf("resources %d-%d/%d", offset, end, total)
	c.Response().Header().Set("Content-Range", contentRange)
	c.Response().Header().Set("Access-Control-Expose-Headers", "Content-Range, X-Total-Count")
}

func handleDBError(c echo.Context, err error) error {
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "unique") || strings.Contains(msg, "duplicate") {
		return c.JSON(http.StatusConflict, echo.Map{"error": "Нарушение уникальности: такая запись уже существует"})
	}
	if strings.Contains(msg, "foreign key") {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Некорректная ссылка на связанную сущность"})
	}
	if strings.Contains(msg, "check constraint") || strings.Contains(msg, "violates check") {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Значение поля не удовлетворяет ограничениям целостности"})
	}
	return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
}

func applyGlobalSearch[T any](query *gorm.DB, q string) *gorm.DB {
	var sample T
	t := reflect.TypeOf(sample)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	var conditions []string
	var values []interface{}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Type.Kind() == reflect.String {
			colName := getColumnName(field)
			if colName == "id" || colName == "-" {
				continue
			}
			conditions = append(conditions, fmt.Sprintf("%s ILIKE ?", colName))
			values = append(values, "%"+q+"%")
		}
	}

	if len(conditions) > 0 {
		return query.Where("("+strings.Join(conditions, " OR ")+")", values...)
	}
	return query
}

func getModelColumns[T any]() map[string]bool {
	cols := map[string]bool{
		"id":         true,
		"created_at": true,
		"updated_at": true,
	}
	var sample T
	t := reflect.TypeOf(sample)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.PkgPath != "" || field.Anonymous {
			continue
		}
		ft := field.Type
		if ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Struct && ft.PkgPath() != "time" && !strings.Contains(strings.ToLower(ft.PkgPath()), "uuid") {
			continue
		}
		col := getColumnName(field)
		if col != "" && col != "-" {
			cols[col] = true
		}
	}
	return cols
}

func getColumnName(field reflect.StructField) string {
	gormTag := field.Tag.Get("gorm")
	if gormTag != "" {
		for _, part := range strings.Split(gormTag, ";") {
			if strings.HasPrefix(part, "column:") {
				return strings.TrimPrefix(part, "column:")
			}
		}
	}
	jsonTag := field.Tag.Get("json")
	if jsonTag != "" && jsonTag != "-" {
		return strings.Split(jsonTag, ",")[0]
	}
	return toSnakeCase(field.Name)
}

func toSnakeCase(str string) string {
	matchFirstCap := regexp.MustCompile("(.)([A-Z][a-z]+)")
	matchAllCap := regexp.MustCompile("([a-z0-9])([A-Z])")
	snake := matchFirstCap.ReplaceAllString(str, "${1}_${2}")
	snake = matchAllCap.ReplaceAllString(snake, "${1}_${2}")
	return strings.ToLower(snake)
}
