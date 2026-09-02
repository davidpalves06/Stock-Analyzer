-- +goose Up

CREATE TABLE valuations (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    ticker TEXT NOT NULL CHECK (ticker <> ''),
    model_type TEXT NOT NULL CHECK (model_type IN ('dcf','ddm','dni','mean-ps','mean-pe','mean-pb','residual-income')),
    shared JSONB NOT NULL,
    assumptions JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, ticker, model_type)
);

CREATE INDEX valuations_user_id_idx ON valuations(user_id);
CREATE INDEX valuations_ticker_idx ON valuations(ticker);

-- +goose Down

DROP TABLE valuations;
