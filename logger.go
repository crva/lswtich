package main

import (
	"fmt"
	"time"
)

type logLevel string

const (
	levelDebug logLevel = "DEBUG"
	levelInfo  logLevel = "INFO"
	levelWarn  logLevel = "WARN"
	levelError logLevel = "ERROR"
)

const logEventName = "app:log"

type logEntry struct {
	Level     string `json:"level"`
	Component string `json:"component"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

var logEmitter func(entry logEntry)

func setLogEmitter(emitter func(entry logEntry)) {
	logEmitter = emitter
}

func log(level logLevel, component, message string) {
	ts := time.Now().Format(time.RFC3339)
	fmt.Printf("[%s][%s][%s] %s\n", level, component, ts, message)

	if logEmitter != nil {
		logEmitter(logEntry{
			Level:     string(level),
			Component: component,
			Message:   message,
			Timestamp: ts,
		})
	}
}

func logf(level logLevel, component, format string, args ...any) {
	log(level, component, fmt.Sprintf(format, args...))
}

func logDebug(component, message string)              { log(levelDebug, component, message) }
func logDebugf(component, format string, args ...any) { logf(levelDebug, component, format, args...) }
func logInfo(component, message string)               { log(levelInfo, component, message) }
func logInfof(component, format string, args ...any)  { logf(levelInfo, component, format, args...) }
func logWarn(component, message string)               { log(levelWarn, component, message) }
func logWarnf(component, format string, args ...any)  { logf(levelWarn, component, format, args...) }
func logError(component, message string)              { log(levelError, component, message) }
func logErrorf(component, format string, args ...any) { logf(levelError, component, format, args...) }
