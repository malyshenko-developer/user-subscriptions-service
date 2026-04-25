package config

import (
	"fmt"
	"os"
)

const (
	EnvPort     = "PORT"
	EnvLogLevel = "LOG_LEVEL"
	EnvDBUrl    = "DB_URL"
)

const (
	DefaultPort     = "8080"
	DefaultLogLevel = "info"
)

type Config struct {
	Port     string
	LogLevel string
	DBUrl    string
}

func GetConfig() (Config, error) {
	port := os.Getenv(EnvPort)
	if port == "" {
		port = DefaultPort
	}

	logLevel := os.Getenv(EnvLogLevel)
	if logLevel == "" {
		logLevel = DefaultLogLevel
	}

	dbUrl := os.Getenv(EnvDBUrl)
	if dbUrl == "" {
		return Config{}, fmt.Errorf("%s must be set", EnvDBUrl)
	}

	return Config{
		Port:     port,
		LogLevel: logLevel,
		DBUrl:    dbUrl,
	}, nil
}
