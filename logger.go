package main

import (
	"fmt"
	"time"
)

type logLevel string

const (
	levelInfo  logLevel = "INFO"
	levelError logLevel = "ERROR"
	levelWarn  logLevel = "WARN"
)

func log(level logLevel, component, message string) {
	ts := time.Now().Format("2006/01/02 15:04:05")
	fmt.Printf("[%s][%s][%s] %s\n", level, component, ts, message)
}

func logf(level logLevel, component, format string, args ...any) {
	log(level, component, fmt.Sprintf(format, args...))
}

func logInfo(component, message string)               { log(levelInfo, component, message) }
func logInfof(component, format string, args ...any)  { logf(levelInfo, component, format, args...) }
func logWarn(component, message string)               { log(levelWarn, component, message) }
func logError(component, message string)              { log(levelError, component, message) }
func logErrorf(component, format string, args ...any) { logf(levelError, component, format, args...) }
