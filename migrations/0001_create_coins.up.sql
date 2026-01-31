CREATE TABLE IF NOT EXISTS coins (
                                     id BIGSERIAL PRIMARY KEY,
                                     symbol TEXT NOT NULL UNIQUE,
                                     name TEXT NOT NULL,
                                     created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );

CREATE INDEX IF NOT EXISTS idx_coins_symbol ON coins(symbol);