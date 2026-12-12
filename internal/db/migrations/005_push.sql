-- Step 9: Web Push alerts (Android first).

-- Where to send a player's alerts: one row per phone or browser.
CREATE TABLE push_subscriptions (
    id         INTEGER PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint   TEXT    NOT NULL UNIQUE,
    p256dh     TEXT    NOT NULL,
    auth       TEXT    NOT NULL,
    user_agent TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);
CREATE INDEX push_subscriptions_user ON push_subscriptions(user_id);

-- Alerts held back by quiet hours or the hourly limit. A job sends them
-- later as one summary.
CREATE TABLE notify_queue (
    id         INTEGER PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind       TEXT    NOT NULL,
    payload    TEXT    NOT NULL,  -- JSON alert
    created_at INTEGER NOT NULL
);
CREATE INDEX notify_queue_user ON notify_queue(user_id);

-- Alerts sent, for the hourly limit.
CREATE TABLE notify_log (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sent_at INTEGER NOT NULL
);
CREATE INDEX notify_log_user ON notify_log(user_id, sent_at);

-- Nudges: at most one per challenge every 6 hours.
ALTER TABLE challenges ADD COLUMN nudged_at INTEGER;

INSERT INTO voice_lines (moment, text) VALUES
    ('nudge', 'Oye! Teri baari hai, bhool gaya kya?');
