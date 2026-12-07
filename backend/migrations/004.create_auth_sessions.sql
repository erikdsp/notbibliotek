-- noqa: disable=RF04

CREATE TABLE musician_sessions (
    token TEXT PRIMARY KEY,
    data BYTEA NOT NULL,
    expiry TIMESTAMPTZ NOT NULL
);

CREATE INDEX musician_sessions_expiry_idx
ON musician_sessions (expiry);

CREATE TABLE admin_sessions (
    token TEXT PRIMARY KEY,
    data BYTEA NOT NULL,
    expiry TIMESTAMPTZ NOT NULL
);

CREATE INDEX admin_sessions_expiry_idx
ON admin_sessions (expiry);
