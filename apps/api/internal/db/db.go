package db

import (
	"fmt"
	"log"

	"spreadsheet/api/internal/config"
	"spreadsheet/api/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(cfg *config.Config) error {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	if err := AutoMigrate(); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database connected and migrated successfully")
	return nil
}

func AutoMigrate() error {
	return DB.AutoMigrate(
		&model.User{},
		&model.Document{},
		&model.DocMember{},
		&model.Table{},
		&model.Row{},
		&model.Operation{},
		&model.DocCollabState{},
	)
}

func GetDB() *gorm.DB {
	return DB
}

func ResetAllData() error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}

	stmt := `
TRUNCATE TABLE
  operations,
  rows,
  tables,
  doc_members,
  doc_collab_states,
  documents,
  users
RESTART IDENTITY CASCADE;
`

	return DB.Exec(stmt).Error
}
