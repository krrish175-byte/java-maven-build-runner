package logger

import (
	"fmt"
	"io"
	"os"
	"time"
)

// ANSI color codes
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
)

// Logger handles logging to both console and file
type Logger struct {
	file    *os.File
	writers []io.Writer
}

// New creates a new logger that writes to both console and file
func New(logFilePath string) (*Logger, error) {
	file, err := os.Create(logFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create log file: %w", err)
	}

	return &Logger{
		file:    file,
		writers: []io.Writer{os.Stdout, file},
	}, nil
}

// Close closes the log file
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// GetFileWriter returns the file writer for streaming output
func (l *Logger) GetFileWriter() io.Writer {
	return l.file
}

// GetMultiWriter returns a writer that writes to both console and file
func (l *Logger) GetMultiWriter() io.Writer {
	return io.MultiWriter(l.writers...)
}

// timestamp returns the current timestamp string
func timestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// log writes a message with optional color to all writers
func (l *Logger) log(level, color, message string) {
	// Write with color to console
	consoleMsg := fmt.Sprintf("%s[%s] [%s]%s %s\n", color, timestamp(), level, colorReset, message)
	fmt.Print(consoleMsg)

	// Write without color to file
	fileMsg := fmt.Sprintf("[%s] [%s] %s\n", timestamp(), level, message)
	if l.file != nil {
		l.file.WriteString(fileMsg)
	}
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log("INFO", colorCyan, message)
}

// Success logs a success message
func (l *Logger) Success(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log("SUCCESS", colorGreen, message)
}

// Warning logs a warning message
func (l *Logger) Warning(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log("WARNING", colorYellow, message)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log("ERROR", colorRed, message)
}

// Step logs a step in the build process
func (l *Logger) Step(step int, format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log(fmt.Sprintf("STEP %d", step), colorBlue, message)
}

// Divider prints a visual divider
func (l *Logger) Divider() {
	divider := "════════════════════════════════════════════════════════════════════════════════"
	fmt.Println(colorBlue + divider + colorReset)
	if l.file != nil {
		l.file.WriteString(divider + "\n")
	}
}
