package repository

import (
	"context"
	"database/sql"
)

// APIKeyRepository permite validar os hashes das chaves sem expô-las.
type APIKeyRepository interface {
	Existe(ctx context.Context, hash string) (bool, error)
	Criar(ctx context.Context, hash string) error
}

// APIKeyDAO implementa APIKeyRepository usando database/sql.
type APIKeyDAO struct {
	db *sql.DB
}

func NewAPIKeyDAO(db *sql.DB) *APIKeyDAO {
	return &APIKeyDAO{db: db}
}

func (d *APIKeyDAO) Existe(ctx context.Context, hash string) (bool, error) {
	var existe bool
	err := d.db.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM api_keys WHERE key_hash = $1)", hash,
	).Scan(&existe)
	return existe, err
}

func (d *APIKeyDAO) Criar(ctx context.Context, hash string) error {
	_, err := d.db.ExecContext(ctx,
		"INSERT INTO api_keys (key_hash) VALUES ($1)", hash,
	)
	return err
}
