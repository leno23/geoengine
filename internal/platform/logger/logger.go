package logger

import (
	"log"
	"os"
)

type Logger struct {
	info  *log.Logger
	error *log.Logger
	warn  *log.Logger
}

func NewLogger() *Logger {
	return &Logger{
		info:  log.New(os.Stdout, "INFO: ", log.LstdFlags),
		error: log.New(os.Stderr, "ERROR: ", log.LstdFlags),
		warn:  log.New(os.Stdout, "WARN: ", log.LstdFlags),
	}
}

func (l *Logger) Info(msg string, keysAndValues ...interface{}) {
	l.info.Println(msg)
}

func (l *Logger) Error(msg string, keysAndValues ...interface{}) {
	l.error.Println(msg)
}

func (l *Logger) Warn(msg string, keysAndValues ...interface{}) {
	l.warn.Println(msg)
}
