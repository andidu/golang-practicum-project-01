CREATE TABLE users (
    login VARCHAR(64) PRIMARY KEY,
    password_hash BYTEA NOT NULL,
    password_salt BYTEA NOT NULL,
    points_current NUMERIC NOT NULL DEFAULT 0 
        CHECK (points_current >= 0),
    points_withdrawn NUMERIC NOT NULL DEFAULT 0 
        CHECK (points_withdrawn >= 0)
);

CREATE TABLE orders (
    id TEXT PRIMARY KEY,
    login VARCHAR(64) NOT NULL REFERENCES users(login),
    kind TEXT NOT NULL
        CHECK (kind IN ('accrual', 'withdrawal')),
    status TEXT NULL
        CHECK (status IN ('NEW', 'PROCESSING', 'INVALID', 'PROCESSED')),
    points NUMERIC NULL
        CHECK (points >= 0),
    timestamp TIMESTAMPTZ NOT NULL

    CONSTRAINT valid_order_fields CHECK (
        (
            kind = 'accrual'
            AND status IS NOT NULL
        )
        OR
        (
            kind = 'withdrawal'
            AND status IS NULL
            AND points IS NOT NULL
            AND points > 0
        )
    )
);