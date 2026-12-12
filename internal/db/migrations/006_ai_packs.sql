-- Steps 10 + 11: AI content refill and theme packs.

-- Theme packs belong to a pair of friends. Their items live in prompts
-- with pack_id set.
CREATE TABLE packs (
    id         INTEGER PRIMARY KEY,
    user_a     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_b     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    game       TEXT    NOT NULL,
    theme      TEXT    NOT NULL,
    status     TEXT    NOT NULL DEFAULT 'cooking'
               CHECK (status IN ('cooking', 'preview', 'approved', 'rejected', 'failed')),
    created_by INTEGER NOT NULL REFERENCES users(id),
    created_at INTEGER NOT NULL,
    ready_at   INTEGER,
    CHECK (user_a < user_b)
);
CREATE INDEX packs_pair ON packs(user_a, user_b, game);

-- Every AI request, for the daily budget and the weekly lines check.
CREATE TABLE ai_calls (
    id         INTEGER PRIMARY KEY,
    kind       TEXT    NOT NULL,  -- refill, lines, pack
    ok         INTEGER NOT NULL,
    note       TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);
CREATE INDEX ai_calls_time ON ai_calls(created_at);

