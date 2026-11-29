package models

import (
	"database/sql"
	"fmt"
)

type executor interface {
	QueryRow(query string, args ...any) *sql.Row
}

func withTx(db *sql.DB, f func(tx *sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transcation: %w", err)
	}
	defer tx.Rollback()

	if err := f(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transcation: %w", err)
	}

	return nil
}
