package utils

import (
	"fmt"
	"log"
	"os"
)

func Logger(level, message string) {
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	levels := map[string]int{
		"debug": 0,
		"info":  1,
		"warn":  2,
		"error": 3,
	}

	currentLevel, ok := levels[logLevel]
	if !ok {
		currentLevel = 1
	}

	msgLevel, ok := levels[level]
	if !ok {
		msgLevel = 1
	}

	if msgLevel >= currentLevel {
		log.Printf("[%s] %s\n", level, message)
	}
}

func FormatError(format string, args ...interface{}) error {
	return fmt.Errorf(format, args...)
}
