package utils

import (
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

// LogLevel represents the logging level
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Logger provides thread-safe logging functionality
type Logger struct {
	level      LogLevel
	resultFile *os.File
	mutex      sync.Mutex
	consoleLog *log.Logger
}

// NewLogger creates a new logger instance
func NewLogger(level string, resultFilePath string) (*Logger, error) {
	logger := &Logger{
		consoleLog: log.New(os.Stdout, "", 0),
	}

	// Parse log level
	switch level {
	case "debug":
		logger.level = DEBUG
	case "info":
		logger.level = INFO
	case "warn":
		logger.level = WARN
	case "error":
		logger.level = ERROR
	default:
		return nil, fmt.Errorf("invalid log level: %s", level)
	}

	// Open result file
	file, err := os.OpenFile(resultFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open result file %s: %w", resultFilePath, err)
	}
	logger.resultFile = file

	return logger, nil
}

// Close closes the logger and any open files
func (l *Logger) Close() error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.resultFile != nil {
		return l.resultFile.Close()
	}
	return nil
}

// log writes a message with the specified level
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	l.mutex.Lock()
	defer l.mutex.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)

	// Color codes for console output
	var colorCode string
	switch level {
	case DEBUG:
		colorCode = "\033[36m" // Cyan
	case INFO:
		colorCode = "\033[32m" // Green
	case WARN:
		colorCode = "\033[33m" // Yellow
	case ERROR:
		colorCode = "\033[31m" // Red
	}
	resetCode := "\033[0m"

	// Log to console with colors
	consoleMessage := fmt.Sprintf("%s[%s] %s%s %s", colorCode, timestamp, level.String(), resetCode, message)
	l.consoleLog.Println(consoleMessage)
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

// LogResult logs a successful authentication result to the result file
func (l *Logger) LogResult(target, protocol, username, password string) error {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	if l.resultFile == nil {
		return fmt.Errorf("result file not initialized")
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	result := fmt.Sprintf("[%s] SUCCESS - Target: %s, Protocol: %s, Username: %s, Password: %s\n",
		timestamp, target, protocol, username, password)

	_, err := l.resultFile.WriteString(result)
	if err != nil {
		return fmt.Errorf("failed to write result: %w", err)
	}

	// Ensure data is written to disk
	if err := l.resultFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync result file: %w", err)
	}

	// Also log to console
	l.Info("SUCCESS - %s://%s - %s:%s", protocol, target, username, password)

	return nil
}

// LogProgress logs progress information for long-running operations
func (l *Logger) LogProgress(completed, total int, operation string) {
	percentage := float64(completed) / float64(total) * 100
	l.Info("Progress: %s - %d/%d (%.1f%%)", operation, completed, total, percentage)
}
