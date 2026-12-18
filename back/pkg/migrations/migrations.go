package migrations

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

// MigrationRecord хранит информацию о применённой SQL-миграции.
type MigrationRecord struct {
	ID        uint      `gorm:"primaryKey"`
	Filename  string    `gorm:"uniqueIndex;size:500;not null"`
	Checksum  string    `gorm:"size:32;not null"`
	AppliedAt time.Time `gorm:"not null"`
}

func (MigrationRecord) TableName() string {
	return "schema_migrations"
}

// MigrationOptions настройки применения миграций.
type MigrationOptions struct {
	Recursive     bool
	Force         bool
	ChecksumCheck bool
	DryRun        bool
}

// DefaultOptions возвращает настройки миграций по умолчанию.
func DefaultOptions() MigrationOptions {
	return MigrationOptions{
		Recursive:     false,
		Force:         false,
		ChecksumCheck: true,
		DryRun:        false,
	}
}

// ApplySQLMigrations применяет SQL-миграции с отслеживанием по чексумме.
func ApplySQLMigrations(db *gorm.DB, dir string, recursive bool) error {
	opts := DefaultOptions()
	opts.Recursive = recursive
	return ApplySQLMigrationsWithOptions(db, dir, opts)
}

// ApplySQLMigrationsWithOptions применяет миграции с расширенными настройками.
func ApplySQLMigrationsWithOptions(db *gorm.DB, dir string, opts MigrationOptions) error {
	if err := db.AutoMigrate(&MigrationRecord{}); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	files, err := listSQLFiles(dir, opts.Recursive)
	if err != nil {
		return fmt.Errorf("failed to list SQL files in %q: %w", dir, err)
	}
	if len(files) == 0 {
		log.Printf("No .sql files found in %q", dir)
		return nil
	}

	applied, err := getAppliedMigrations(db)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	appliedCount := 0
	skippedCount := 0

	for _, file := range files {
		relPath, err := filepath.Rel(dir, file)
		if err != nil {
			relPath = filepath.Base(file)
		}

		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read %q: %w", file, err)
		}
		if strings.TrimSpace(string(content)) == "" {
			continue
		}

		checksum := calculateChecksum(content)
		if record, exists := applied[relPath]; exists {
			if opts.ChecksumCheck && record.Checksum != checksum {
				log.Printf("WARNING: migration %s was modified after being applied", relPath)
			}
			if !opts.Force {
				skippedCount++
				continue
			}
		}

		if opts.DryRun {
			log.Printf("Would apply migration: %s", relPath)
			continue
		}

		if err := db.Exec(string(content)).Error; err != nil {
			return fmt.Errorf("failed to apply %q: %w", relPath, err)
		}

		record := MigrationRecord{
			Filename:  relPath,
			Checksum:  checksum,
			AppliedAt: time.Now(),
		}
		if existing, ok := applied[relPath]; ok {
			record.ID = existing.ID
		}
		if err := db.Save(&record).Error; err != nil {
			return fmt.Errorf("failed to record migration %q: %w", relPath, err)
		}

		log.Printf("Applied migration: %s", relPath)
		appliedCount++
	}

	log.Printf("Migrations complete: %d applied, %d skipped", appliedCount, skippedCount)
	return nil
}

func getAppliedMigrations(db *gorm.DB) (map[string]MigrationRecord, error) {
	var records []MigrationRecord
	if err := db.Find(&records).Error; err != nil {
		return nil, err
	}
	result := make(map[string]MigrationRecord, len(records))
	for _, r := range records {
		result[r.Filename] = r
	}
	return result, nil
}

func calculateChecksum(content []byte) string {
	hash := md5.Sum(content)
	return hex.EncodeToString(hash[:])
}

func listSQLFiles(dir string, recursive bool) ([]string, error) {
	var files []string
	isUpMigration := func(name string) bool {
		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, ".down.sql") ||
			strings.HasSuffix(lower, "_down.sql") ||
			strings.HasSuffix(lower, "_rollback.sql") {
			return false
		}
		return strings.HasSuffix(lower, ".sql")
	}

	if recursive {
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && isUpMigration(info.Name()) {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	} else {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if !entry.IsDir() && isUpMigration(entry.Name()) {
				files = append(files, filepath.Join(dir, entry.Name()))
			}
		}
	}

	sort.Strings(files)
	return files, nil
}
