package main

import (
	"MedMeasureCALS/internal/api"
	"MedMeasureCALS/internal/reports"
	"MedMeasureCALS/internal/utils"
	"MedMeasureCALS/pkg/migrations"
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	db, err := utils.InitDB()
	if err != nil {
		log.Fatalf("Database initialization error: %v", err)
	}

	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		migrationsDir = "./migrations"
	}
	if err := migrations.ApplySQLMigrations(db, migrationsDir, false); err != nil {
		log.Printf("Migration warning: %v", err)
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{echo.GET, echo.POST, echo.PUT, echo.PATCH, echo.DELETE, echo.OPTIONS},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		ExposeHeaders:    []string{"Content-Range", "X-Total-Count"},
		AllowCredentials: false,
	}))

	api.SetupRoutes(e, db)

	reportService := reports.NewReportService(db)
	reportHandler := reports.NewReportHandler(*reportService)
	reportHandler.RegisterRoutes(e)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start("0.0.0.0:" + port))
}
