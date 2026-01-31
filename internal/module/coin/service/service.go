package service

import (
	"context"
	"strings"

	"github.com/yourorg/coin-service/internal/apperr"
	"github.com/yourorg/coin-service/internal/module/coin/model"
)

type Service struct {
	repo Repo
}

func New(repo Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateCoin(ctx context.Context, symbol, name string) (model.Coin, error) {
	symbol = strings.TrimSpace(symbol)
	name = strings.TrimSpace(name)

	if symbol == "" || name == "" {
		return model.Coin{}, apperr.ErrInvalidInput
	}
	if len(symbol) > 20 || len(name) > 100 {
		return model.Coin{}, apperr.ErrInvalidInput
	}
	return s.repo.Create(ctx, symbol, name)
}

func (s *Service) ListCoins(ctx context.Context) ([]model.Coin, error) {
	return s.repo.List(ctx)
}

func (s *Service) GetCoin(ctx context.Context, id int64) (model.Coin, error) {
	if id <= 0 {
		return model.Coin{}, apperr.ErrInvalidInput
	}

	return s.repo.GetByID(ctx, id)
}
