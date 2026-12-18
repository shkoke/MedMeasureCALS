package utils

import (
	"MedMeasureCALS/internal/models"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// InitDB инициализирует подключение к PostgreSQL с повторными попытками и выполняет AutoMigrate.
func InitDB() (*gorm.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "medadmin")
	password := getEnv("DB_PASSWORD", "medadmin_pass")
	dbname := getEnv("DB_NAME", "med_measure_cals")
	timezone := getEnv("DB_TIMEZONE", "Europe/Samara")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=%s",
		host, port, user, password, dbname, timezone,
	)

	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= 15; attempt++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			sqlDB, sqlErr := db.DB()
			if sqlErr == nil && sqlDB.Ping() == nil {
				break
			}
			if sqlErr != nil {
				err = sqlErr
			}
		}
		log.Printf("Waiting for PostgreSQL (%d/15): %v", attempt, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS pgcrypto;`).Error; err != nil {
		log.Printf("Warning: pgcrypto extension check failed: %v", err)
	}

	err = db.AutoMigrate(
		&models.Department{},
		&models.Person{},
		&models.Employee{},
		&models.DeviceType{},
		&models.MedicalDevice{},
		&models.DeviceStatus{},
		&models.VerificationHistory{},
		&models.MaintenanceLog{},
		&models.OperationLog{},
	)
	if err != nil {
		return nil, fmt.Errorf("auto-migrate failed: %w", err)
	}

	return db, nil
}
