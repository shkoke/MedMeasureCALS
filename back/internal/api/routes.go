package api

import (
	"MedMeasureCALS/internal/models"
	"MedMeasureCALS/internal/utils"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func registerCRUD[T any](e *echo.Echo, path string, db *gorm.DB) {
	e.GET(path, utils.GenericListHandler[T](db))
	e.POST(path, utils.GenericPostHandler[T](db))
	e.GET(path+"/:id", utils.GenericGetHandler[T](db))
	e.PUT(path+"/:id", utils.GenericPatchHandler[T](db))
	e.DELETE(path+"/:id", utils.GenericDeleteHandler[T](db))
}

// SetupRoutes регистрирует healthcheck и CRUD-эндпоинты для всех 8 сущностей.
func SetupRoutes(e *echo.Echo, db *gorm.DB) {
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, echo.Map{"status": "ok"})
	})

	registerCRUD[models.Department](e, "/departments", db)
	registerCRUD[models.Person](e, "/persons", db)
	registerCRUD[models.Employee](e, "/employees", db)
	registerCRUD[models.DeviceType](e, "/device-types", db)
	registerCRUD[models.MedicalDevice](e, "/medical-devices", db)
	registerCRUD[models.DeviceStatus](e, "/device-statuses", db)
	registerCRUD[models.VerificationHistory](e, "/verification-histories", db)
	registerCRUD[models.MaintenanceLog](e, "/maintenance-logs", db)
	registerCRUD[models.OperationLog](e, "/operation-logs", db)
}
