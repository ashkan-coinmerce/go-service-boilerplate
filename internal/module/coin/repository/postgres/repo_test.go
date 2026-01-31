package postgres

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/yourorg/coin-service/internal/apperr"
)

func setupDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_DSN not set; skipping repo integration tests")
	}

	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)

	// quick ping
	require.NoError(t, db.Ping())

	// clean table for test isolation
	t.Cleanup(func() {
		_, _ = db.Exec(`TRUNCATE TABLE coins RESTART IDENTITY`)
		_ = db.Close()
	})

	return db
}

func TestRepo_Create_GetByID_List(t *testing.T) {
	db := setupDB(t)
	repo := New(db)
	ctx := context.Background()

	// Arrange: create two coins
	c1, err := repo.Create(ctx, "BTC", "Bitcoin")
	require.NoError(t, err)
	require.Greater(t, c1.ID, int64(0))
	require.False(t, c1.CreatedAt.IsZero())

	c2, err := repo.Create(ctx, "ETH", "Ethereum")
	require.NoError(t, err)
	require.Greater(t, c2.ID, c1.ID)
	require.False(t, c2.CreatedAt.IsZero())

	// Act: GetByID
	got1, err := repo.GetByID(ctx, c1.ID)
	require.NoError(t, err)
	require.Equal(t, c1.ID, got1.ID)
	require.Equal(t, "BTC", got1.Symbol)
	require.Equal(t, "Bitcoin", got1.Name)

	// Act: List (should be DESC by id => c2 first)
	list, err := repo.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 2)

	require.Equal(t, c2.ID, list[0].ID)
	require.Equal(t, c2.Symbol, list[0].Symbol)

	require.Equal(t, c1.ID, list[1].ID)
	require.Equal(t, c1.Symbol, list[1].Symbol)
}

func TestRepo_GetByID_NotFound(t *testing.T) {
	db := setupDB(t)
	repo := New(db)
	ctx := context.Background()

	_, err := repo.GetByID(ctx, 999999)
	require.Error(t, err)
	require.ErrorIs(t, err, apperr.ErrNotFound)
}

func TestRepo_List_Empty(t *testing.T) {
	db := setupDB(t)
	repo := New(db)
	ctx := context.Background()

	list, err := repo.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 0)
}

func TestRepo_Create_UniqueSymbol(t *testing.T) {
	db := setupDB(t)
	repo := New(db)
	ctx := context.Background()

	_, err := repo.Create(ctx, "BTC", "Bitcoin")
	require.NoError(t, err)

	_, err = repo.Create(ctx, "BTC", "Bitcoin Again")
	require.Error(t, err)
}

func TestRepo_ContextCanceled(t *testing.T) {
	db := setupDB(t)
	repo := New(db)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := repo.List(ctx)
	require.Error(t, err)
}

func TestRepo_Create_TimestampsReasonable(t *testing.T) {
	db := setupDB(t)
	repo := New(db)
	ctx := context.Background()

	c, err := repo.Create(ctx, "SOL", "Solana")
	require.NoError(t, err)

	require.WithinDuration(t, time.Now(), c.CreatedAt, 2*time.Minute)
}
