// Example SQL store for invoice numbers. Add the SQL driver of your choice.
package main

import (
	"context"
	"database/sql"

	"github.com/Demetrius-ch/go-fcfa/invoice"
)

type SQLStore struct {
	db *sql.DB
}

func (s *SQLStore) Next(ctx context.Context, scope string) (int64, error) {
	var next int64
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO invoice_sequences(scope, last_value)
		 VALUES($1, 1)
		 ON CONFLICT(scope) DO UPDATE
		 SET last_value = invoice_sequences.last_value + 1
		 RETURNING last_value`, scope).Scan(&next)
	return next, err
}

func (s *SQLStore) Reset(ctx context.Context, scope string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO invoice_sequences(scope, last_value) VALUES($1, 0)
		 ON CONFLICT(scope) DO UPDATE SET last_value = 0`, scope)
	return err
}

var _ invoice.Store = (*SQLStore)(nil)
