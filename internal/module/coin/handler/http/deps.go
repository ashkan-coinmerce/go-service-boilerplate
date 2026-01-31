package http

import (
	"context"

	"github.com/yourorg/coin-service/internal/module/coin/model"
)

type CoinService interface {
	CreateCoin(ctx context.Context, symbol, name string) (model.Coin, error)
	ListCoins(ctx context.Context) ([]model.Coin, error)
	GetCoin(ctx context.Context, id int64) (model.Coin, error)
}
