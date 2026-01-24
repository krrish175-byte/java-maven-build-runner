package logger

import (
	"fmt"
	"io"
	"os"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
)

type Logger struct {
	file    *os.File
	writers []io.Writer
}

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

func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

func (l *Logger) GetFileWriter() io.Writer {
	return l.file
}

func (l *Logger) GetMultiWriter() io.Writer {
	return io.MultiWriter(l.writers...)
}

func timestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func (l *Logger) log(level, color, message string) {
	consoleMsg := fmt.Sprintf("%s[%s] [%s]%s %s\n", color, timestamp(), level, colorReset, message)
	fmt.Print(consoleMsg)

	fileMsg := fmt.Sprintf("[%s] [%s] %s\n", timestamp(), level, message)
	if l.file != nil {
		l.file.WriteString(fileMsg)
	}
}

func (l *Logger) Info(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log("INFO", colorCyan, message)
}

func (l *Logger) Success(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log("SUCCESS", colorGreen, message)
}

func (l *Logger) Warning(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log("WARNING", colorYellow, message)
}

func (l *Logger) Error(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log("ERROR", colorRed, message)
}

func (l *Logger) Step(step int, format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.log(fmt.Sprintf("STEP %d", step), colorBlue, message)
}

func (l *Logger) Divider() {
	divider := "════════════════════════════════════════════════════════════════════════════════"
	fmt.Println(colorBlue + divider + colorReset)
	if l.file != nil {
		l.file.WriteString(divider + "\n")
	}
}
