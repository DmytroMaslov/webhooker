package posgres

import (
	"context"
	"database/sql"
	"webhooker/internal/storage/api"

	otelUtil "webhooker/internal/otel"
)

type StorageRegistry struct {
	db *sql.DB
	tx Tx
}

func NewStorageRegistry(db *sql.DB, tx Tx) *StorageRegistry {
	if tx == nil {
		return &StorageRegistry{
			db: db,
			tx: db,
		}
	}
	return &StorageRegistry{
		db: db,
		tx: tx,
	}
}

func (r *StorageRegistry) OrderStorage() api.OrderStorage {
	return NewOrderStorage(r.db, r.tx)
}

func (r *StorageRegistry) EventStorage() api.EventStorage {
	return NewEventStorage(r.db, r.tx)
}

type Tx interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

func (r *StorageRegistry) Transaction(ctx context.Context, fn func(repo api.StorageRegistry) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	newrepo := NewStorageRegistry(r.db, tx)

	if err := fn(newrepo); err != nil {
		if err := tx.Rollback(); err != nil {
			return err
		}
		return err
	}
	_, span := otelUtil.StartSpan(ctx, "Transaction.Commit")
	defer span.End()
	if err := tx.Commit(); err != nil {
		return err
	}

	return err
}
