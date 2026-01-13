package config

import (
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	Environment EnvironmentConfig
	Database    DatabaseConfig
	Server      ServerConfig
}

type EnvironmentConfig struct {
	Name string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
}

type ServerConfig struct {
	Host string
	Port string
}

func (e *EnvironmentConfig) IsDevelopment() bool {
	return e.Name == "dev" || e.Name == "development"
}

func Load() Config {
	_ = godotenv.Load()
	return Config{
		Environment: EnvironmentConfig{
			Name: getEnvWithDefault("ENV_NAME", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnvWithDefault("DATABASE_HOST", "localhost"),
			Port:     getEnvWithDefault("DATABASE_PORT", "5432"),
			Name:     getEnvWithDefault("DATABASE_NAME", "template"),
			User:     getEnvWithDefault("DATABASE_USER", "template"),
			Password: getEnvWithDefault("DATABASE_PASSWORD", "template"),
			SSLMode:  getEnvWithDefault("DATABASE_SSL_MODE", "disable"),
		},
		Server: ServerConfig{
			Host: getEnvWithDefault("SERVER_HOST", "localhost"),
			Port: getEnvWithDefault("SERVER_PORT", "50051"),
		},
	}
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}
