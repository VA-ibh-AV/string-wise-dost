-- Polite dost voice, daily streaks, and a fresh look at the tutorial.

-- 1. Replace every dost line with a polite set: the "aap" form, no
--    tu/tum, nothing crude. Past moments are moved to a new line of the
--    same kind, so the feed history reads politely too.
UPDATE voice_lines SET source = 'old';

INSERT INTO voice_lines (moment, text) VALUES
    -- Lines the app shows on its own screens.
    ('home_greeting', 'Hello dost, bored? Chaliye, ek game ho jaaye!'),
    ('first_welcome', 'Hello dost, bored? Chaliye, boredom ka ilaaj karte hain.'),
    ('your_turn',     'Aapki baari, dost!'),
    ('waiting',       'Dost abhi soch rahe hain...'),
    ('too_long',      'Thoda zyada ho gaya, dost?'),
    ('rps_lock',      'Chaal chal di, ab dekhte hain!'),
    ('fooled_friend', 'Kya chaal chali, dost!'),
    ('h2h_win',       'Jeet aapki, dost! Party kab hai?'),
    ('lost_3',        'Teen baar haar? Ek chai break le lijiye!'),
    ('not_enough',    'Credits kam pad gaye, dost. Thoda khel lijiye, phir maangiye.'),
    ('too_many',      'Bas kijiye, warna boss dekh lenge!'),
    ('empty_inbox',   'Inbox khaali hai. Dost ko ek game bhejiye!'),
    ('wrong_pin',     'Arre, PIN bhool gaye kya?'),
    ('pack_cooking',  'Masala daal rahe hain, tab tak ek chai pee lijiye.'),
    ('broke',         'Arre, kuch gadbad ho gayi. Ek baar phir try kijiye?'),

    -- Feed moments.
    ('caught_lie', 'Kaali zubaan hai aapki!'),
    ('caught_lie', 'Pakad liya aapne! Kamaal ki nazar hai.'),
    ('caught_lie', 'Aapse kuch chhupta hi nahi!'),
    ('caught_lie', 'Detective ho kya aap?'),
    ('caught_lie', 'Jhooth pakda gaya, maan gaye aapko.'),
    ('caught_lie', 'Agli baar aur achha jhooth sochna padega!'),

    ('friend_fooled_you', 'Dost dost na raha...'),
    ('friend_fooled_you', 'Waah, kya acting ki hai aapne!'),
    ('friend_fooled_you', 'Itna achha jhooth? Oscar dijiye inhe!'),
    ('friend_fooled_you', 'Agli baar yeh jaadu nahi chalega.'),
    ('friend_fooled_you', 'Badla zaroor liya jaayega!'),
    ('friend_fooled_you', 'Aapki baaton mein aa gaye hum.'),

    ('right_answer', 'Wah dost, kya baat hai!'),
    ('right_answer', 'Ekdum sahi jawab!'),
    ('right_answer', 'Dimaag ki batti jal gayi!'),
    ('right_answer', 'Aap toh mind reader nikle!'),
    ('right_answer', 'Bilkul sahi pakda, dost!'),
    ('right_answer', 'Dosti ho toh aisi, sab pata hai!'),

    ('wrong_answer', 'Arre, so close! Bas thoda sa reh gaya.'),
    ('wrong_answer', 'Tukka nahi laga, agli baar pakka!'),
    ('wrong_answer', 'Koi baat nahi, agla round aapka.'),
    ('wrong_answer', 'Itne paas, phir bhi itne door!'),
    ('wrong_answer', 'Dil pe mat lijiye, dost.'),

    ('drawing_fail', '{sender} ki drawing samajhna mushkil tha!'),
    ('drawing_fail', 'Modern art lag raha tha, dost!'),
    ('drawing_fail', 'Drawing achhi thi, bas samajh nahi aayi.'),
    ('drawing_fail', '{sender}, thodi practice aur ho jaaye?'),
    ('drawing_fail', 'Picasso bhi soch mein pad jaate!'),

    ('h2h_loss', 'Is baar aap jeet gaye, agli baar meri baari!'),
    ('h2h_loss', 'Haar maan li, par sirf aaj ke liye.'),
    ('h2h_loss', 'Rematch toh banta hai!'),
    ('h2h_loss', 'Kismat aapke saath thi aaj.'),
    ('h2h_loss', 'Achha khele, dost! Phir milte hain.'),

    ('tie', 'Barabar ki takkar!'),
    ('tie', 'Kaante ki takkar!'),
    ('tie', 'Na aap jeete, na hum.'),
    ('tie', 'Dono champion nikle!'),
    ('tie', 'Ek aur round ho jaaye?'),

    ('expired', 'Naraz hoon main.'),
    ('expired', 'Waqt nikal gaya, dost.'),
    ('expired', 'Itna intezaar? Agli baar jaldi kijiye.'),
    ('expired', 'Ghadi nahi ruki, game chala gaya.'),
    ('expired', 'Koi baat nahi, ek naya game bhejte hain.'),

    ('nudge', 'Jawab dijiye jaldi, intezaar ho raha hai!'),
    ('nudge', 'Aapki baari hai, dost! Bhool gaye kya?'),
    ('nudge', 'Chai thandi ho rahi hai, reply kijiye.'),
    ('nudge', 'Ek chhota sa game, bas do minute!'),
    ('nudge', 'Dost, aapka intezaar hai!'),

    ('dare_request', 'Aaj aapki himmat dekhte hain!'),
    ('dare_request', 'Dare accept kijiye, dost!'),
    ('dare_request', 'Darr ke aage jeet hai!'),
    ('dare_request', 'Chaliye, ho jaaye ek dare.'),
    ('dare_request', 'Ab peeche mat hatiye!'),

    ('dare_skipped', 'Dare skip kar diya? Koi nahi, agli baar!'),
    ('dare_skipped', 'Is baar chhod diya, agli baar pakka?'),
    ('dare_skipped', 'Thoda darr gaye kya?'),
    ('dare_skipped', 'Skip toh kiya, par credits bhi gaye!'),
    ('dare_skipped', 'Agla dare aur mazedaar hoga.'),

    ('rejected', 'Itna bhi nahi kar sakte mere liye?'),
    ('rejected', 'Dil toot gaya, dost.'),
    ('rejected', 'Koi baat nahi, kuch aur sochte hain.'),
    ('rejected', 'Mana kar diya? Theek hai, agli baar!'),
    ('rejected', 'Thoda aur sochiye na, please?'),

    ('coupon_owed', 'Udhaar baaki hai, dost: {owed_to} ki {reward}!'),
    ('coupon_owed', 'Wada pakka: {owed_to} ki {reward}!'),
    ('coupon_owed', '{owed_to} ki {reward} ka intezaar shuru!'),
    ('coupon_owed', 'Hisaab likh liya: {owed_to} ki {reward}.'),
    ('coupon_owed', '{owed_to} ki {reward} ready rakhiye, dost!'),

    ('coupon_done', 'Hisaab barabar!'),
    ('coupon_done', 'Wada poora hua, waah!'),
    ('coupon_done', 'Dosti ka hisaab saaf.'),
    ('coupon_done', 'Shukriya, dost! Maza aa gaya.'),
    ('coupon_done', 'Ho gaya! Ab agla game?'),

    ('streak_7', '{days} din ki streak! Dosti ho toh aisi.'),
    ('streak_7', '{days} din lagatar! Waah, dost.'),
    ('streak_7', 'Streak chal rahi hai, nazar na lage!'),

    ('streak_end', 'Laga di nazar!'),
    ('streak_end', 'Streak toot gayi. Chaliye, phir se shuru karte hain.'),
    ('streak_end', 'Koi baat nahi, nayi streak aaj se!');

UPDATE moments SET line_id = (
    SELECT MIN(v.id) FROM voice_lines v WHERE v.moment = moments.kind AND v.source = 'builtin')
WHERE EXISTS (SELECT 1 FROM voice_lines v WHERE v.moment = moments.kind AND v.source = 'builtin');

DELETE FROM voice_lines WHERE source = 'old' AND id NOT IN (SELECT line_id FROM moments);
UPDATE voice_lines SET status = 'retired' WHERE source = 'old';

-- 2. Daily streaks: who in a pair played on which India day.
CREATE TABLE pair_days (
    user_a   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_b   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day      TEXT    NOT NULL,  -- YYYY-MM-DD, India time
    a_played INTEGER NOT NULL DEFAULT 0,
    b_played INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_a, user_b, day),
    CHECK (user_a < user_b)
);

-- Once-a-day jobs per pair: the 8 pm reminder, the streak-end line.
CREATE TABLE streak_events (
    user_a INTEGER NOT NULL,
    user_b INTEGER NOT NULL,
    day    TEXT    NOT NULL,
    kind   TEXT    NOT NULL,  -- reminder, ended
    PRIMARY KEY (user_a, user_b, day, kind)
);

-- 3. Show the tutorial and every guide again, to check the new words.
UPDATE users SET tutorial_done = 0, guides_seen = '[]';

-- 4. Emoji Guess songs: recent hits (2016 onwards) instead of the old
--    list. Bollywood songs keep the "song" group; English (Hollywood)
--    songs get their own group, so wrong options stay the same kind.
DELETE FROM prompts WHERE game = 'emoji_guess' AND group_tag = 'song' AND pack_id IS NULL;

INSERT INTO prompts (game, text, group_tag) VALUES
    ('emoji_guess', 'Kala Chashma', 'song'), ('emoji_guess', 'Kesariya', 'song'),
    ('emoji_guess', 'Apna Bana Le', 'song'), ('emoji_guess', 'Raataan Lambiyan', 'song'),
    ('emoji_guess', 'Tum Kya Mile', 'song'), ('emoji_guess', 'Jhoome Jo Pathaan', 'song'),
    ('emoji_guess', 'Besharam Rang', 'song'), ('emoji_guess', 'Chaleya', 'song'),
    ('emoji_guess', 'Zinda Banda', 'song'), ('emoji_guess', 'Naatu Naatu', 'song'),
    ('emoji_guess', 'Srivalli', 'song'), ('emoji_guess', 'Tere Vaaste', 'song'),
    ('emoji_guess', 'What Jhumka', 'song'), ('emoji_guess', 'Heeriye', 'song'),
    ('emoji_guess', 'Satranga', 'song'), ('emoji_guess', 'Pehle Bhi Main', 'song'),
    ('emoji_guess', 'Arjan Vailly', 'song'), ('emoji_guess', 'O Maahi', 'song'),
    ('emoji_guess', 'Tauba Tauba', 'song'), ('emoji_guess', 'Aaj Ki Raat', 'song'),
    ('emoji_guess', 'Sajni', 'song'), ('emoji_guess', 'Ghungroo', 'song'),
    ('emoji_guess', 'Bekhayali', 'song'), ('emoji_guess', 'Malang', 'song'),
    ('emoji_guess', 'Dilbar', 'song'), ('emoji_guess', 'Aankh Marey', 'song'),
    ('emoji_guess', 'Swag Se Swagat', 'song'), ('emoji_guess', 'Bom Diggy Diggy', 'song'),
    ('emoji_guess', 'Garmi', 'song'), ('emoji_guess', 'Tera Ban Jaunga', 'song'),
    ('emoji_guess', 'Shayad', 'song'), ('emoji_guess', 'Lut Gaye', 'song'),
    ('emoji_guess', 'Param Sundari', 'song'), ('emoji_guess', 'Pasoori', 'song'),
    ('emoji_guess', 'Ve Maahi', 'song'), ('emoji_guess', 'Kamariya', 'song'),
    ('emoji_guess', 'Butta Bomma', 'song'), ('emoji_guess', 'Phir Aur Kya Chahiye', 'song'),
    ('emoji_guess', 'Coca Cola', 'song'), ('emoji_guess', 'Lehra Do', 'song'),

    ('emoji_guess', 'Shape of You', 'english_song'), ('emoji_guess', 'Despacito', 'english_song'),
    ('emoji_guess', 'Blinding Lights', 'english_song'), ('emoji_guess', 'Bad Guy', 'english_song'),
    ('emoji_guess', 'Levitating', 'english_song'), ('emoji_guess', 'Stay', 'english_song'),
    ('emoji_guess', 'Flowers', 'english_song'), ('emoji_guess', 'As It Was', 'english_song'),
    ('emoji_guess', 'Anti-Hero', 'english_song'), ('emoji_guess', 'Perfect', 'english_song'),
    ('emoji_guess', 'Believer', 'english_song'), ('emoji_guess', 'Senorita', 'english_song'),
    ('emoji_guess', 'Dance Monkey', 'english_song'), ('emoji_guess', 'Watermelon Sugar', 'english_song'),
    ('emoji_guess', 'Peaches', 'english_song'), ('emoji_guess', 'Calm Down', 'english_song'),
    ('emoji_guess', 'Cruel Summer', 'english_song'), ('emoji_guess', 'Espresso', 'english_song'),
    ('emoji_guess', 'Havana', 'english_song'), ('emoji_guess', 'Closer', 'english_song'),
    ('emoji_guess', 'Cheap Thrills', 'english_song'), ('emoji_guess', 'Heat Waves', 'english_song'),
    ('emoji_guess', 'Old Town Road', 'english_song'), ('emoji_guess', 'Someone You Loved', 'english_song'),
    ('emoji_guess', 'Attention', 'english_song'), ('emoji_guess', 'Easy On Me', 'english_song'),
    ('emoji_guess', 'Save Your Tears', 'english_song'), ('emoji_guess', 'Drivers License', 'english_song'),
    ('emoji_guess', 'Unholy', 'english_song'), ('emoji_guess', 'Die With A Smile', 'english_song'),
    ('emoji_guess', 'APT.', 'english_song'), ('emoji_guess', 'Birds of a Feather', 'english_song'),
    ('emoji_guess', 'Vampire', 'english_song'), ('emoji_guess', 'Houdini', 'english_song'),
    ('emoji_guess', 'Golden', 'english_song'), ('emoji_guess', 'Beautiful Things', 'english_song');
