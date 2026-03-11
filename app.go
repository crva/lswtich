package main

import (
	"context"
	"fmt"
)

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if err := InitDatabase(); err != nil {
		logErrorf("app", "Failed to initialize database: %v", err)
	}
}

func (a *App) shutdown(ctx context.Context) {
	if err := CloseDatabase(); err != nil {
		logErrorf("app", "Failed to close database: %v", err)
	}
}

func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) AddAccount(username, password, notes string) (map[string]interface{}, error) {
	account, err := SaveAccount(username, password, notes)
	if err != nil {
		logErrorf("app", "AddAccount failed for '%s': %v", username, err)
		return nil, err
	}
	return map[string]interface{}{
		"id":        account.ID,
		"username":  account.Username,
		"password":  account.Password,
		"notes":     account.Notes,
		"createdAt": account.CreatedAt,
		"updatedAt": account.UpdatedAt,
	}, nil
}

func (a *App) GetAllAccounts() ([]map[string]interface{}, error) {
	accounts, err := ListAccounts()
	if err != nil {
		logErrorf("app", "GetAllAccounts failed: %v", err)
		return nil, err
	}

	result := make([]map[string]interface{}, 0, len(accounts))
	for _, acc := range accounts {
		result = append(result, map[string]interface{}{
			"id":        acc.ID,
			"username":  acc.Username,
			"password":  acc.Password,
			"notes":     acc.Notes,
			"createdAt": acc.CreatedAt,
			"updatedAt": acc.UpdatedAt,
		})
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
