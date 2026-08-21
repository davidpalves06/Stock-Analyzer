-- +goose Up

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    modified_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted BOOLEAN NOT NULL DEFAULT FALSE,
    deleted_at TIMESTAMPTZ,
    last_login_at TIMESTAMPTZ
);

CREATE INDEX users_username_active_idx ON users (username) WHERE deleted = FALSE;
CREATE INDEX users_email_active_idx ON users (email) WHERE deleted = FALSE;

-- +goose Down

DROP TABLE users;
