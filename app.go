package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context
}

type accountResponse map[string]interface{}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	setLogEmitter(func(entry logEntry) {
		runtime.EventsEmit(a.ctx, logEventName, entry)
	})

	if err := InitDatabase(); err != nil {
		logErrorf("app", "Failed to initialize database: %v", err)
	}
}

func (a *App) shutdown(ctx context.Context) {
	setLogEmitter(nil)

	if err := CloseDatabase(); err != nil {
		logErrorf("app", "Failed to close database: %v", err)
	}
}

func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func toAccountResponse(account Account) accountResponse {
	return accountResponse{
		"id":        account.ID,
		"username":  account.Username,
		"password":  account.Password,
		"notes":     account.Notes,
		"createdAt": account.CreatedAt,
		"updatedAt": account.UpdatedAt,
	}
}

func (a *App) AddAccount(username, password, notes string) (map[string]interface{}, error) {
	account, err := SaveAccount(username, password, notes)
	if err != nil {
		logErrorf("app", "AddAccount failed for '%s': %v", username, err)
		return nil, err
	}
	return toAccountResponse(*account), nil
}

func (a *App) GetAllAccounts() ([]map[string]interface{}, error) {
	accounts, err := ListAccounts()
	if err != nil {
		logErrorf("app", "GetAllAccounts failed: %v", err)
		return nil, err
	}

	result := make([]map[string]interface{}, 0, len(accounts))
	for _, acc := range accounts {
		result = append(result, toAccountResponse(acc))
	}
	return result, nil
}

func (a *App) GetAccountCredentials(id int) (map[string]string, error) {
	account, err := GetAccount(id)
	if err != nil {
		return nil, err
	}
	return map[string]string{
		"username": account.Username,
		"password": account.Password,
	}, nil
}

func (a *App) UpdateAccountInfo(id int, username, password, notes string) error {
	return UpdateAccount(id, username, password, notes)
}

func (a *App) RemoveAccount(id int) error {
	return DeleteAccount(id)
}

func (a *App) GetRiotClientPath() (string, error) {
	path, err := GetRiotClientPath()
	if err != nil {
		logErrorf("settings", "Failed to read Riot client path: %v", err)
		return "", err
	}

	if strings.TrimSpace(path) == "" {
		logWarn("settings", "Riot client path is not configured")
	} else {
		logInfof("settings", "Loaded Riot client path (%s)", filepath.Base(path))
	}

	return path, nil
}

func (a *App) SaveRiotClientPath(path string) error {
	logInfo("settings", "Saving Riot client path from settings modal")
	if err := SetRiotClientPath(path); err != nil {
		logErrorf("settings", "Failed to save Riot client path: %v", err)
		return err
	}

	logInfof("settings", "Riot client path saved (%s)", filepath.Base(strings.TrimSpace(path)))
	return nil
}

func (a *App) GetShowLogsPanel() (bool, error) {
	showLogs, err := GetShowLogsPanel()
	if err != nil {
		logErrorf("settings", "Failed to read show logs preference: %v", err)
		return false, err
	}

	logInfof("settings", "Loaded show logs preference: %t", showLogs)
	return showLogs, nil
}

func (a *App) SaveShowLogsPanel(showLogs bool) error {
	logInfof("settings", "Saving show logs preference: %t", showLogs)
	if err := SetShowLogsPanel(showLogs); err != nil {
		logErrorf("settings", "Failed to save show logs preference: %v", err)
		return err
	}

	return nil
}

func (a *App) ChooseRiotClientPath() (string, error) {
	logInfo("settings", "Opening file picker for Riot client executable")
	selectedPath, err := a.openRiotClientPathDialog("Locate RiotClientServices.exe")
	if err != nil {
		logErrorf("settings", "Riot client picker failed: %v", err)
		return "", err
	}

	normalized := strings.TrimSpace(selectedPath)
	if normalized == "" {
		logInfo("settings", "Riot client picker canceled by user")
		return "", nil
	}

	logInfof("settings", "Selected Riot client path candidate (%s) - awaiting save", filepath.Base(normalized))
	return normalized, nil
}

func (a *App) openRiotClientPathDialog(title string) (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: `C:\Riot Games\Riot Client`,
		Filters: []runtime.FileFilter{
			{DisplayName: "Executables (*.exe)", Pattern: "*.exe"},
		},
	})
}
