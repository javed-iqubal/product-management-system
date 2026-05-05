package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort  string
	GrpcPort string
	DBHost   string
	DBPort   string
	DBUser   string
	DBPass   string
	DBName   string
	DBSSL    string
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		AppPort:  getEnv("APP_PORT", "8080"),
		GrpcPort: getEnv("GRPC_PORT", "50051"),
		DBHost:   getEnv("DB_HOST", "localhost"),
		DBPort:   getEnv("DB_PORT", "5432"),
		DBUser:   getEnv("DB_USER", "postgres"),
		DBPass:   getEnv("DB_PASSWORD", "password"),
		DBName:   getEnv("DB_NAME", "productdb"),
		DBSSL:    getEnv("DB_SSLMODE", "disable"),
	}

	log.Println("Configuration loaded")
	return cfg
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
