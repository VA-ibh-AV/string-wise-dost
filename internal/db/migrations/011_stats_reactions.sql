-- Each player's result in a finished game, for head-to-head stats.
-- result: won, lost, tie, or played (took part without a point, like
-- the sender of a Would You Rather question).
CREATE TABLE game_results (
    challenge_id INTEGER NOT NULL REFERENCES challenges(id) ON DELETE CASCADE,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    friend_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    game         TEXT    NOT NULL,
    result       TEXT    NOT NULL CHECK (result IN ('won', 'lost', 'tie', 'played')),
    finished_at  INTEGER NOT NULL,
    PRIMARY KEY (challenge_id, user_id)
);
CREATE INDEX game_results_pair ON game_results(user_id, friend_id, finished_at);

-- Emoji reactions on a finished game: one per player.
CREATE TABLE challenge_reactions (
    challenge_id INTEGER NOT NULL REFERENCES challenges(id) ON DELETE CASCADE,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    emoji        TEXT    NOT NULL,
    created_at   INTEGER NOT NULL,
    PRIMARY KEY (challenge_id, user_id)
);

-- Short replies under a finished game.
CREATE TABLE challenge_replies (
    id           INTEGER PRIMARY KEY,
    challenge_id INTEGER NOT NULL REFERENCES challenges(id) ON DELETE CASCADE,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    text         TEXT    NOT NULL,
    created_at   INTEGER NOT NULL
);
CREATE INDEX challenge_replies_c ON challenge_replies(challenge_id, id);

-- Weekly recaps already sent, one per pair and week (week = its Monday).
CREATE TABLE recaps (
    user_a INTEGER NOT NULL,
    user_b INTEGER NOT NULL,
    week   TEXT    NOT NULL,
    PRIMARY KEY (user_a, user_b, week)
);

-- Dost lines for the weekly recap.
INSERT INTO voice_lines (moment, text) VALUES
    ('weekly_win', 'Is hafte {winner} aage rahe. Agle hafte phir muqabla!'),
    ('weekly_win', '{winner} ne hafta jeet liya. Badhai ho!'),
    ('weekly_win', 'Hafte ke champion: {winner}! Agla hafta kiska hoga?'),
    ('weekly_win', '{winner} ka hafta shaandaar raha. Ab badla lene ki baari!'),
    ('weekly_win', 'Is baar {winner} ne baazi maari. Agle hafte dekhte hain!'),
    ('weekly_tie', 'Barabar ki takkar rahi, dost!'),
    ('weekly_tie', 'Hafta barabari par khatam. Kya jodi hai!'),
    ('weekly_tie', 'Na koi aage, na koi peeche. Wah!'),
    ('weekly_tie', 'Dono ne barabar khela. Agle hafte faisla hoga!'),
    ('weekly_tie', 'Barabar score! Agla hafta tie-breaker hai.'),
    ('weekly_quiet', 'Yeh hafta shaant raha. Ek game ho jaaye?'),
    ('weekly_quiet', 'Hafta bina khel ke guzar gaya. Chaliye, shuru karte hain!'),
    ('weekly_quiet', 'Dost aapko yaad kar rahe hain. Ek game bhejiye!'),
    ('weekly_quiet', 'Shaant hafta tha. Agle hafte dhamaal karte hain!'),
    ('weekly_quiet', 'Koi game nahi is hafte? Chaliye, ek ho jaaye!');
