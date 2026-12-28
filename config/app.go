package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level         slog.Level
	Format        string
	SlowQueryTime int // Threshold for slow query logging in milliseconds
}

// Global logging configuration
var AppLogConfig LoggingConfig

// InitLogConfig initializes the logging configuration
func InitLogConfig() LoggingConfig {
	// Determine environment
	isDev := IsDevelopment()

	// Configure log level from environment or use defaults
	logLevelStr := strings.ToUpper(os.Getenv("LOG_LEVEL"))
	logLevel := slog.LevelInfo

	if isDev && logLevelStr == "" {
		logLevel = slog.LevelDebug
	} else {
		switch logLevelStr {
		case "DEBUG":
			logLevel = slog.LevelDebug
		case "INFO":
			logLevel = slog.LevelInfo
		case "WARN":
			logLevel = slog.LevelWarn
		case "ERROR":
			logLevel = slog.LevelError
		}
	}

	// Configure log format
	logFormat := os.Getenv("LOG_FORMAT")
	if logFormat == "" {
		if isDev {
			logFormat = "text"
		} else {
			logFormat = "json"
		}
	}

	// Configure slow query threshold
	slowQueryTime := 200 // Default 200ms
	if os.Getenv("SLOW_QUERY_TIME") != "" {
		_, _ = fmt.Sscanf(os.Getenv("SLOW_QUERY_TIME"), "%d", &slowQueryTime)
	}

	// Set global config
	AppLogConfig = LoggingConfig{
		Level:         logLevel,
		Format:        logFormat,
		SlowQueryTime: slowQueryTime,
	}

	return AppLogConfig
}

func GetPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		return "5050"
	}
	return port
}
