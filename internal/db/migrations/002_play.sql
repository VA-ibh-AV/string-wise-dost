-- Steps 3 + 4: challenges, credits, built-in rewards, coupons,
-- dost voice lines and moments. All times are Unix seconds (UTC).

CREATE TABLE challenges (
    id          INTEGER PRIMARY KEY,
    game        TEXT    NOT NULL,
    from_user   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_user     INTEGER REFERENCES users(id) ON DELETE CASCADE, -- NULL until an invited friend joins
    turn_user   INTEGER REFERENCES users(id) ON DELETE SET NULL, -- whose move it is; NULL when over
    pack_id     INTEGER,                                         -- theme pack (step 11)
    payload     TEXT    NOT NULL,                                -- JSON shown to the friend
    answer      TEXT    NOT NULL,                                -- JSON hidden until finished
    response    TEXT,                                            -- JSON, the friend's answer
    status      TEXT    NOT NULL DEFAULT 'waiting' CHECK (status IN ('waiting', 'finished', 'expired')),
    created_at  INTEGER NOT NULL,
    expires_at  INTEGER,                                         -- NULL while the invite is pending
    finished_at INTEGER,
    invite_code TEXT
);
CREATE INDEX challenges_to   ON challenges(to_user, status);
CREATE INDEX challenges_from ON challenges(from_user, status);

ALTER TABLE invites ADD COLUMN challenge_id INTEGER REFERENCES challenges(id) ON DELETE SET NULL;

-- Every credit change, like a bank passbook. users.credits is the
-- running balance, updated in the same transaction.
CREATE TABLE credit_ledger (
    id           INTEGER PRIMARY KEY,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount       INTEGER NOT NULL,
    reason       TEXT    NOT NULL,
    challenge_id INTEGER REFERENCES challenges(id) ON DELETE SET NULL,
    coupon_id    INTEGER,
    created_at   INTEGER NOT NULL
);
CREATE INDEX credit_ledger_user ON credit_ledger(user_id, created_at);

-- Rewards a pair can redeem. Built-in ones have no pair set.
CREATE TABLE rewards (
    id         INTEGER PRIMARY KEY,
    kind       TEXT    NOT NULL CHECK (kind IN ('cookie', 'dare', 'custom')),
    user_a     INTEGER REFERENCES users(id) ON DELETE CASCADE,
    user_b     INTEGER REFERENCES users(id) ON DELETE CASCADE,
    name       TEXT    NOT NULL,
    cost       INTEGER,                 -- NULL: the writer sets it (dares)
    created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    status     TEXT    NOT NULL DEFAULT 'approved',
    created_at INTEGER NOT NULL
);
INSERT INTO rewards (id, kind, name, cost, created_at) VALUES
    (1, 'cookie', 'Cookie', 10, 0),
    (2, 'dare', 'Request a dare', NULL, 0);

-- Redeemed rewards still owed. from_user redeemed (is owed), to_user owes.
CREATE TABLE coupons (
    id         INTEGER PRIMARY KEY,
    reward_id  INTEGER NOT NULL REFERENCES rewards(id),
    from_user  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_user    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    cost       INTEGER NOT NULL,
    note       TEXT,                    -- the dare text
    status     TEXT    NOT NULL DEFAULT 'owed' CHECK (status IN ('owed', 'done', 'skipped')),
    created_at INTEGER NOT NULL,
    closed_at  INTEGER
);
CREATE INDEX coupons_to   ON coupons(to_user, status);
CREATE INDEX coupons_from ON coupons(from_user, status);

-- Dost voice lines, picked at random per moment. {name} blanks are
-- filled from the moment's vars when shown.
CREATE TABLE voice_lines (
    id         INTEGER PRIMARY KEY,
    moment     TEXT    NOT NULL,
    text       TEXT    NOT NULL,
    source     TEXT    NOT NULL DEFAULT 'builtin',
    season     TEXT,
    status     TEXT    NOT NULL DEFAULT 'live' CHECK (status IN ('live', 'retired')),
    laughs     INTEGER NOT NULL DEFAULT 0,
    mehs       INTEGER NOT NULL DEFAULT 0,
    created_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX voice_lines_moment ON voice_lines(moment, status);

INSERT INTO voice_lines (moment, text) VALUES
    ('home_greeting',    'Hello dost, bored? Chal, ek game ho jaaye!'),
    ('first_welcome',    'Hello dost, bored? Chal, boredom ka ilaaj karte hain.'),
    ('your_turn',        'Teri baari, dost!'),
    ('waiting',          'Dost abhi soch mein hai...'),
    ('nudge',            'Jawab de jaldi, warna dhar dungi!'),
    ('expired',          'Naraz hoon main.'),
    ('too_long',         'Zyada nahi bol rahe ho?'),
    ('rps_lock',         'Mantra phook dunga!'),
    ('right_answer',     'Wah dost, kya baat hai!'),
    ('wrong_answer',     'Arre, so close! Bas thoda sa reh gaya.'),
    ('fooled_friend',    'Pagal bana diya, dost!'),
    ('friend_fooled_you','Dost dost na raha...'),
    ('caught_lie',       'Kaali zubaan hai tumhari!'),
    ('drawing_fail',     'Itna bura koi kaise ho sakta hai?'),
    ('h2h_win',          'Jeet tumhari, dost! Party kab hai?'),
    ('h2h_loss',         'Beizzati mat karo mere saath!'),
    ('lost_3',           'Phone dena apna, phek ke maarna hai!'),
    ('streak_end',       'Laga di nazar!'),
    ('tie',              'Barabar ki takkar!'),
    ('dare_request',     'Aaj main dhara jaaunga!'),
    ('dare_skipped',     'Dare skip kiya? Kohni marungi!'),
    ('rejected',         'Itna bhi nahi kar sakte mere liye?'),
    ('coupon_owed',      'Udhaar baaki hai, dost: {owed_to} ki {reward}!'),
    ('coupon_done',      'Hisaab barabar!'),
    ('not_enough',       'Credits khatam, dost. Pehle khel, phir maang.'),
    ('too_many',         'Bas kar, warna I-card udke aayega udhar!'),
    ('empty_inbox',      'Inbox khaali hai. Chal, dost ko chhed!'),
    ('wrong_pin',        'Arre, PIN bhool gaye kya?'),
    ('pack_cooking',     'Masala daal rahe hain, ek chai pi le tab tak.'),
    ('broke',            'Arre yaar, kuch toh gadbad hai. Phir se try kar?');

-- Dost lines both friends see (result screen, dost feed).
-- said_by NULL means Dost itself says it.
CREATE TABLE moments (
    id           INTEGER PRIMARY KEY,
    user_a       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_b       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    challenge_id INTEGER REFERENCES challenges(id) ON DELETE SET NULL,
    coupon_id    INTEGER REFERENCES coupons(id) ON DELETE SET NULL,
    kind         TEXT    NOT NULL,
    line_id      INTEGER NOT NULL REFERENCES voice_lines(id),
    said_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    vars         TEXT    NOT NULL DEFAULT '{}',  -- JSON: names and ids for the line and caption
    created_at   INTEGER NOT NULL,
    CHECK (user_a < user_b)
);
CREATE INDEX moments_a ON moments(user_a, id);
CREATE INDEX moments_b ON moments(user_b, id);
CREATE INDEX moments_challenge ON moments(challenge_id);

CREATE TABLE moment_reactions (
    moment_id INTEGER NOT NULL REFERENCES moments(id) ON DELETE CASCADE,
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind      TEXT    NOT NULL CHECK (kind IN ('laugh', 'meh')),
    PRIMARY KEY (moment_id, user_id)
);
