package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	APPEnv          string
	APP_PORT        string
	ResetDBOnStart  bool
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	DBSSLMode       string
	JWTSecret       string
	JWTAccessTTL    time.Duration
	JWTRefreshTTL   time.Duration
	UploadDir       string
	UploadMaxSizeMB int64
}

func Load() *Config {
	godotenv.Load()

	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "8080"
	}

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "127.0.0.1"
	}

	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	dbSSLMode := os.Getenv("DB_SSLMODE")
	if dbSSLMode == "" {
		dbSSLMode = "disable"
	}

	accessTTL := 120
	if v := os.Getenv("JWT_ACCESS_TTL_MINUTES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			accessTTL = n
		}
	}

	refreshTTL := 168
	if v := os.Getenv("JWT_REFRESH_TTL_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			refreshTTL = n
		}
	}

	uploadMaxSize := int64(10)
	if v := os.Getenv("UPLOAD_MAX_SIZE_MB"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			uploadMaxSize = n
		}
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "uploads"
	}

	return &Config{
		APPEnv:          os.Getenv("APP_ENV"),
		APP_PORT:        appPort,
		ResetDBOnStart:  strings.EqualFold(os.Getenv("RESET_DB_ON_START"), "true"),
		DBHost:          dbHost,
		DBPort:          dbPort,
		DBUser:          os.Getenv("DB_USER"),
		DBPassword:      os.Getenv("DB_PASSWORD"),
		DBName:          os.Getenv("DB_NAME"),
		DBSSLMode:       dbSSLMode,
		JWTSecret:       os.Getenv("JWT_SECRET"),
		JWTAccessTTL:    time.Duration(accessTTL) * time.Minute,
		JWTRefreshTTL:   time.Duration(refreshTTL) * time.Hour,
		UploadDir:       uploadDir,
		UploadMaxSizeMB: uploadMaxSize,
	}
}
