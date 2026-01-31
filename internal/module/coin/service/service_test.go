package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/yourorg/coin-service/internal/module/coin/service/mocks"

	"github.com/yourorg/coin-service/internal/apperr"
	"github.com/yourorg/coin-service/internal/module/coin/model"
)

func TestService_CreateCoin(t *testing.T) {
	t.Parallel()

	type tc struct {
		name        string
		symbol      string
		coinName    string
		mockSetup   func(m *mocks.Repo)
		wantErrIs   error
		wantCoin    model.Coin
		assertMocks bool
	}

	ctx := context.Background()

	cases := []tc{
		{
			name:      "invalid - empty symbol",
			symbol:    "   ",
			coinName:  "Bitcoin",
			wantErrIs: apperr.ErrInvalidInput,
		},
		{
			name:      "invalid - empty name",
			symbol:    "BTC",
			coinName:  "   ",
			wantErrIs: apperr.ErrInvalidInput,
		},
		{
			name:      "invalid - symbol too long",
			symbol:    "123456789012345678901", // 21 chars
			coinName:  "Bitcoin",
			wantErrIs: apperr.ErrInvalidInput,
		},
		{
			name:      "invalid - name too long",
			symbol:    "BTC",
			coinName:  string(make([]byte, 101)),
			wantErrIs: apperr.ErrInvalidInput,
		},
		{
			name:     "ok - trims inputs and calls repo",
			symbol:   "  BTC  ",
			coinName: "  Bitcoin  ",
			mockSetup: func(m *mocks.Repo) {
				m.
					On("Create", mock.Anything, "BTC", "Bitcoin").
					Return(model.Coin{ID: 1, Symbol: "BTC", Name: "Bitcoin"}, nil).
					Once()
			},
			wantCoin:    model.Coin{ID: 1, Symbol: "BTC", Name: "Bitcoin"},
			assertMocks: true,
		},
		{
			name:     "repo error passes through",
			symbol:   "BTC",
			coinName: "Bitcoin",
			mockSetup: func(m *mocks.Repo) {
				m.
					On("Create", mock.Anything, "BTC", "Bitcoin").
					Return(model.Coin{}, errors.New("db down")).
					Once()
			},
			wantErrIs:   errors.New("db down"),
			assertMocks: true,
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			m := new(mocks.Repo)
			if c.mockSetup != nil {
				c.mockSetup(m)
			}
			svc := New(m)

			got, err := svc.CreateCoin(ctx, c.symbol, c.coinName)

			if c.wantErrIs != nil {
				require.Error(t, err)
				if errors.Is(c.wantErrIs, apperr.ErrInvalidInput) {
					require.ErrorIs(t, err, apperr.ErrInvalidInput)
				}
				return
			}

			require.NoError(t, err)
			require.Equal(t, c.wantCoin.ID, got.ID)
			require.Equal(t, c.wantCoin.Symbol, got.Symbol)
			require.Equal(t, c.wantCoin.Name, got.Name)

			if c.assertMocks {
				m.AssertExpectations(t)
			}
		})
	}
}

func TestService_ListCoins(t *testing.T) {
	t.Parallel()

	type tc struct {
		name      string
		mockSetup func(m *mocks.Repo)
		want      []model.Coin
		wantErrIs error
	}

	ctx := context.Background()

	cases := []tc{
		{
			name: "ok - returns repo result",
			mockSetup: func(m *mocks.Repo) {
				m.On("List", mock.Anything).
					Return([]model.Coin{
						{ID: 1, Symbol: "BTC", Name: "Bitcoin"},
						{ID: 2, Symbol: "ETH", Name: "Ethereum"},
					}, nil).
					Once()
			},
			want: []model.Coin{
				{ID: 1, Symbol: "BTC", Name: "Bitcoin"},
				{ID: 2, Symbol: "ETH", Name: "Ethereum"},
			},
		},
		{
			name: "repo error passes through",
			mockSetup: func(m *mocks.Repo) {
				m.On("List", mock.Anything).
					Return([]model.Coin(nil), errors.New("db down")).
					Once()
			},
			wantErrIs: errors.New("db down"),
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			m := new(mocks.Repo)
			c.mockSetup(m)

			svc := New(m)
			got, err := svc.ListCoins(ctx)

			if c.wantErrIs != nil {
				require.Error(t, err)
				m.AssertExpectations(t)
				return
			}

			require.NoError(t, err)
			require.Equal(t, c.want, got)
			m.AssertExpectations(t)
		})
	}
}

func TestService_GetCoin(t *testing.T) {
	t.Parallel()

	type tc struct {
		name      string
		id        int64
		mockSetup func(m *mocks.Repo)
		want      model.Coin
		wantErrIs error
	}

	ctx := context.Background()

	cases := []tc{
		{
			name:      "invalid - id <= 0",
			id:        0,
			wantErrIs: apperr.ErrInvalidInput,
		},
		{
			name: "ok - passes through",
			id:   10,
			mockSetup: func(m *mocks.Repo) {
				m.On("GetByID", mock.Anything, int64(10)).
					Return(model.Coin{ID: 10, Symbol: "BTC", Name: "Bitcoin"}, nil).
					Once()
			},
			want: model.Coin{ID: 10, Symbol: "BTC", Name: "Bitcoin"},
		},
		{
			name: "not found passes through",
			id:   999,
			mockSetup: func(m *mocks.Repo) {
				m.On("GetByID", mock.Anything, int64(999)).
					Return(model.Coin{}, apperr.ErrNotFound).
					Once()
			},
			wantErrIs: apperr.ErrNotFound,
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			m := new(mocks.Repo)
			if c.mockSetup != nil {
				c.mockSetup(m)
			}
			svc := New(m)

			got, err := svc.GetCoin(ctx, c.id)

			if c.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, c.wantErrIs)
				return
			}

			require.NoError(t, err)
			require.Equal(t, c.want, got)
			m.AssertExpectations(t)
		})
	}
}
