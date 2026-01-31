package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/yourorg/coin-service/internal/apperr"
	"github.com/yourorg/coin-service/internal/module/coin/model"
)

type Repo struct {
	db *sql.DB
}

func New(db *sql.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) Create(ctx context.Context, symbol, name string) (model.Coin, error) {
	var c model.Coin
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO coins (symbol, name) VALUES ($1, $2)
		 RETURNING id, symbol, name, created_at`,
		symbol, name,
	).Scan(&c.ID, &c.Symbol, &c.Name, &c.CreatedAt)
	return c, err
}

func (r *Repo) List(ctx context.Context) ([]model.Coin, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, symbol, name, created_at
		 FROM coins
		 ORDER BY id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.Coin, 0, 64)
	for rows.Next() {
		var c model.Coin
		if err := rows.Scan(&c.ID, &c.Symbol, &c.Name, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) GetByID(ctx context.Context, id int64) (model.Coin, error) {
	var c model.Coin
	err := r.db.QueryRowContext(ctx,
		`SELECT id, symbol, name, created_at
		 FROM coins
		 WHERE id = $1`,
		id,
	).Scan(&c.ID, &c.Symbol, &c.Name, &c.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return model.Coin{}, apperr.ErrNotFound
	}

	return c, err
}
