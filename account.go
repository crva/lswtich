package main

import (
	"database/sql"
	"fmt"
	"time"
)

type Account struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func SaveAccount(username, password, notes string) (*Account, error) {
	db := GetDB()
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	result, err := db.Exec(
		`INSERT INTO accounts (username, password, notes, created_at, updated_at)
		 VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
		username, password, notes,
	)
	if err != nil {
		logErrorf("database", "Failed to save account '%s': %v", username, err)
		return nil, fmt.Errorf("failed to save account: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get account ID: %w", err)
	}

	logInfof("database", "Created account #%d '%s'", id, username)
	account, err := GetAccount(int(id))
	if err != nil {
		return nil, fmt.Errorf("failed to read saved account: %w", err)
	}
	return account, nil
}

func GetAccount(id int) (*Account, error) {
	db := GetDB()
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	var a Account
	err := db.QueryRow(
		`SELECT id, username, password, notes, created_at, updated_at FROM accounts WHERE id = ?`, id,
	).Scan(&a.ID, &a.Username, &a.Password, &a.Notes, &a.CreatedAt, &a.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("account #%d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	return &a, nil
}

func ListAccounts() ([]Account, error) {
	db := GetDB()
	if db == nil {
		return nil, fmt.Errorf("database not initialized")
	}

	rows, err := db.Query(
		`SELECT id, username, password, notes, created_at, updated_at FROM accounts ORDER BY created_at DESC`,
	)
	if err != nil {
		logErrorf("database", "Failed to list accounts: %v", err)
		return nil, fmt.Errorf("failed to list accounts: %w", err)
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.ID, &a.Username, &a.Password, &a.Notes, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan account: %w", err)
		}
		accounts = append(accounts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed during account iteration: %w", err)
	}

	logInfof("database", "Listed %d accounts", len(accounts))
	return accounts, nil
}

func UpdateAccount(id int, username, password, notes string) error {
	db := GetDB()
	if db == nil {
		return fmt.Errorf("database not initialized")
	}

	result, err := db.Exec(
		`UPDATE accounts SET username = ?, password = ?, notes = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		username, password, notes, id,
	)
	if err != nil {
		logErrorf("database", "Failed to update account #%d: %v", id, err)
		return fmt.Errorf("failed to update account: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("account #%d not found", id)
	}

	logInfof("database", "Updated account #%d '%s'", id, username)
	return nil
}

func DeleteAccount(id int) error {
	db := GetDB()
	if db == nil {
		return fmt.Errorf("database not initialized")
	}

	result, err := db.Exec(`DELETE FROM accounts WHERE id = ?`, id)
	if err != nil {
		logErrorf("database", "Failed to delete account #%d: %v", id, err)
		return fmt.Errorf("failed to delete account: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("account #%d not found", id)
	}

	logInfof("database", "Deleted account #%d", id)
	return nil
}
