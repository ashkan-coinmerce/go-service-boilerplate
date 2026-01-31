package service

import (
	"context"

	"github.com/yourorg/coin-service/internal/module/coin/model"
)

type Repo interface {
	Create(ctx context.Context, symbol, name string) (model.Coin, error)
	List(ctx context.Context) ([]model.Coin, error)
	GetByID(ctx context.Context, id int64) (model.Coin, error)
}
