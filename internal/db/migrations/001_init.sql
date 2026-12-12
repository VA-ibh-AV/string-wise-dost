-- Step 1: players, sessions, invites, friendships.
-- All times are Unix seconds (UTC).

CREATE TABLE users (
    id              INTEGER PRIMARY KEY,
    name            TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    pin_hash        TEXT    NOT NULL,
    avatar          TEXT    NOT NULL,
    credits         INTEGER NOT NULL DEFAULT 0 CHECK (credits >= 0),
    tutorial_done   INTEGER NOT NULL DEFAULT 0,
    guides_seen     TEXT    NOT NULL DEFAULT '[]',  -- JSON array of game slugs
    notify_settings TEXT    NOT NULL DEFAULT '{}',  -- JSON object
    failed_pins     INTEGER NOT NULL DEFAULT 0,     -- wrong PINs since last success or lock
    locked_until    INTEGER NOT NULL DEFAULT 0,     -- login refused until this time
    created_at      INTEGER NOT NULL
);

-- token holds the SHA-256 (hex) of the cookie value, so a leaked
-- database file does not leak live sessions.
CREATE TABLE sessions (
    token      TEXT    PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL
);
CREATE INDEX sessions_user ON sessions(user_id);

CREATE TABLE invites (
    code       TEXT    PRIMARY KEY,
    from_user  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    used_by    INTEGER REFERENCES users(id) ON DELETE SET NULL,
    expires_at INTEGER NOT NULL,
    created_at INTEGER NOT NULL
);

-- One row per pair; user_a is always the smaller id.
CREATE TABLE friendships (
    user_a     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_b     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (user_a, user_b),
    CHECK (user_a < user_b)
);
CREATE INDEX friendships_b ON friendships(user_b);
