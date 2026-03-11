package main

import (
	"context"
	"fmt"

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
