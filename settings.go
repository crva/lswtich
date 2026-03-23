package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const riotClientPathSettingKey = "riot_client_path"
const showLogsPanelSettingKey = "show_logs_panel"

func GetSetting(key string) (string, error) {
	db := GetDB()
	if db == nil {
		return "", fmt.Errorf("database not initialized")
	}

	var value string
	err := db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get setting '%s': %w", key, err)
	}

	return value, nil
}

func SetSetting(key, value string) error {
	db := GetDB()
	if db == nil {
		return fmt.Errorf("database not initialized")
	}

	_, err := db.Exec(
		`INSERT INTO settings (key, value, updated_at)
		 VALUES (?, ?, CURRENT_TIMESTAMP)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP`,
		key,
		value,
	)
	if err != nil {
		return fmt.Errorf("failed to set setting '%s': %w", key, err)
	}

	return nil
}

func GetRiotClientPath() (string, error) {
	return GetSetting(riotClientPathSettingKey)
}

func GetShowLogsPanel() (bool, error) {
	rawValue, err := GetSetting(showLogsPanelSettingKey)
	if err != nil {
		return false, err
	}

	normalized := strings.TrimSpace(strings.ToLower(rawValue))
	switch normalized {
	case "1", "true", "yes", "on":
		return true, nil
	case "", "0", "false", "no", "off":
		return false, nil
	default:
		logWarnf("settings", "Invalid '%s' value '%s', defaulting to false", showLogsPanelSettingKey, rawValue)
		return false, nil
	}
}

func SetRiotClientPath(path string) error {
	normalizedPath := strings.TrimSpace(path)
	if normalizedPath == "" {
		logWarn("settings", "Rejected empty Riot client path")
		return fmt.Errorf("riot client path cannot be empty")
	}

	if err := validateRiotClientPath(normalizedPath); err != nil {
		logWarnf("settings", "Rejected Riot client path '%s': %v", normalizedPath, err)
		return err
	}

	if err := SetSetting(riotClientPathSettingKey, normalizedPath); err != nil {
		logErrorf("settings", "Failed writing Riot client path to DB: %v", err)
		return err
	}

	logInfo("settings", "Persisted Riot client path to database")
	return nil
}

func SetShowLogsPanel(enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}

	if err := SetSetting(showLogsPanelSettingKey, value); err != nil {
		logErrorf("settings", "Failed writing show logs preference to DB: %v", err)
		return err
	}

	logInfof("settings", "Persisted show logs preference: %t", enabled)
	return nil
}

func validateRiotClientPath(path string) error {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".exe" {
		return fmt.Errorf("riot client path must point to an .exe file")
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("riot client path is invalid: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("riot client path must be a file, not a directory")
	}

	return nil
}
