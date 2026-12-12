-- Steps 5 + 6: custom rewards (propose, approve, change, remove) and
-- the prompts used by Would You Rather and How Well Do You Know Me.

-- A cost change is a new 'proposed' row that replaces the old one once
-- approved. asked_by is who asked for a removal.
-- Reward status: proposed, approved, rejected, removal_requested, removed.
ALTER TABLE rewards ADD COLUMN replaces INTEGER REFERENCES rewards(id);
ALTER TABLE rewards ADD COLUMN asked_by INTEGER REFERENCES users(id) ON DELETE SET NULL;
CREATE INDEX rewards_pair ON rewards(user_a, user_b, status);

-- Every word, title and question a game can use. options is a JSON
-- array for question games. pack_id is for theme packs (step 11).
CREATE TABLE prompts (
    id         INTEGER PRIMARY KEY,
    game       TEXT    NOT NULL,
    text       TEXT    NOT NULL,
    options    TEXT,
    group_tag  TEXT,
    difficulty INTEGER NOT NULL DEFAULT 1,
    source     TEXT    NOT NULL DEFAULT 'builtin',
    pack_id    INTEGER,
    created_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX prompts_game ON prompts(game, pack_id);

-- Prompts a pair has already played, so they are not repeated.
CREATE TABLE prompt_seen (
    user_a    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_b    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    prompt_id INTEGER NOT NULL REFERENCES prompts(id) ON DELETE CASCADE,
    seen_at   INTEGER NOT NULL,
    PRIMARY KEY (user_a, user_b, prompt_id),
    CHECK (user_a < user_b)
);

-- Would You Rather: a question and its 2 choices.
INSERT INTO prompts (game, text, options) VALUES
    ('would_you_rather', 'Mountains or beach?', '["Mountains","Beach"]'),
    ('would_you_rather', 'Chai or coffee for the rest of your life?', '["Chai","Coffee"]'),
    ('would_you_rather', 'Work from home forever or office with free lunch?', '["Work from home","Office with free lunch"]'),
    ('would_you_rather', 'Watch the match in the stadium or at home with friends?', '["Stadium","Home with friends"]'),
    ('would_you_rather', 'Biryani or pizza?', '["Biryani","Pizza"]'),
    ('would_you_rather', 'Road trip or flight?', '["Road trip","Flight"]'),
    ('would_you_rather', 'Early morning or late night?', '["Early morning","Late night"]'),
    ('would_you_rather', 'Shah Rukh movies or Salman movies?', '["Shah Rukh","Salman"]'),
    ('would_you_rather', 'Rain in Mumbai or winter in Delhi?', '["Mumbai rain","Delhi winter"]'),
    ('would_you_rather', 'Golgappe or samosa?', '["Golgappe","Samosa"]'),
    ('would_you_rather', 'Never use WhatsApp again or never use Instagram again?', '["No WhatsApp","No Instagram"]'),
    ('would_you_rather', 'Sing at the office party or dance at it?', '["Sing","Dance"]'),
    ('would_you_rather', 'Be famous on Instagram or rich and unknown?', '["Famous","Rich and unknown"]'),
    ('would_you_rather', 'Old Bollywood songs or new ones?', '["Old songs","New songs"]'),
    ('would_you_rather', 'Goa with friends or Manali with family?', '["Goa with friends","Manali with family"]'),
    ('would_you_rather', 'Always be 10 minutes late or 20 minutes early?', '["10 minutes late","20 minutes early"]'),
    ('would_you_rather', 'Meetings all day or emails all day?', '["Meetings","Emails"]'),
    ('would_you_rather', 'Read the book or watch the movie?', '["Book","Movie"]'),
    ('would_you_rather', 'Cook every meal or wash every dish?', '["Cook","Wash dishes"]'),
    ('would_you_rather', 'Live without AC or without a fridge?', '["No AC","No fridge"]'),
    ('would_you_rather', 'Vada pav or dosa?', '["Vada pav","Dosa"]'),
    ('would_you_rather', 'Win a trip abroad or a new phone?', '["Trip abroad","New phone"]'),
    ('would_you_rather', 'Test cricket or IPL?', '["Test cricket","IPL"]'),
    ('would_you_rather', 'Talk to animals or speak every language?', '["Talk to animals","Every language"]'),
    ('would_you_rather', 'Train journey or bus journey?', '["Train","Bus"]'),
    ('would_you_rather', 'Pani puri challenge or spicy chilli challenge?', '["Pani puri","Spicy chilli"]'),
    ('would_you_rather', 'Have a pet dog or a pet cat?', '["Dog","Cat"]'),
    ('would_you_rather', 'Holi or Diwali?', '["Holi","Diwali"]'),
    ('would_you_rather', 'Lose your phone or your wallet?', '["Phone","Wallet"]'),
    ('would_you_rather', 'Sweet or spicy?', '["Sweet","Spicy"]'),
    ('would_you_rather', 'Be the boss or be the best friend of the boss?', '["The boss","Boss''s best friend"]'),
    ('would_you_rather', 'Movie in a theatre or at home in pyjamas?', '["Theatre","Home in pyjamas"]'),
    ('would_you_rather', 'Four-day work week or double salary with six days?', '["Four-day week","Double salary"]'),
    ('would_you_rather', 'Have a personal chef or a personal driver?', '["Chef","Driver"]'),
    ('would_you_rather', 'Ladoo or jalebi?', '["Ladoo","Jalebi"]'),
    ('would_you_rather', 'Be stuck in a lift with your boss or with a stranger?', '["Boss","Stranger"]'),
    ('would_you_rather', 'Sunrise trek or sunset cruise?', '["Sunrise trek","Sunset cruise"]'),
    ('would_you_rather', 'Give up sugar or give up salt for a month?', '["Sugar","Salt"]'),
    ('would_you_rather', 'Antakshari or dumb charades?', '["Antakshari","Dumb charades"]'),
    ('would_you_rather', 'Live in a big city or a small hill town?', '["Big city","Hill town"]');

-- How Well Do You Know Me: a question about you and 4 options.
INSERT INTO prompts (game, text, options) VALUES
    ('know_me', 'What do I order at a cafe?', '["Cappuccino","Cold coffee","Masala chai","Just water"]'),
    ('know_me', 'My go-to midnight snack?', '["Maggi","Chips","Leftovers","Ice cream"]'),
    ('know_me', 'Which song do I sing in the shower?', '["Old Kishore Kumar","Latest Bollywood hit","English pop","I don''t sing"]'),
    ('know_me', 'What do I do first after waking up?', '["Check my phone","Drink water","Snooze again","Make chai"]'),
    ('know_me', 'My dream holiday?', '["Ladakh","Maldives","Europe","My bed"]'),
    ('know_me', 'How do I get to work?', '["Metro","Car","Bike","Auto or cab"]'),
    ('know_me', 'My favourite festival?', '["Diwali","Holi","Eid","Christmas"]'),
    ('know_me', 'What am I most scared of?', '["Lizards","Heights","Deadlines","Public speaking"]'),
    ('know_me', 'My comfort food?', '["Dal chawal","Rajma chawal","Pizza","Momos"]'),
    ('know_me', 'What do I do on a Sunday?', '["Sleep till noon","Go out","Binge a series","Clean the house"]'),
    ('know_me', 'Which superpower would I pick?', '["Teleport","Invisibility","Read minds","Stop time"]'),
    ('know_me', 'My favourite kind of movie?', '["Comedy","Action","Romance","Thriller"]'),
    ('know_me', 'How many alarms do I set?', '["One","Two or three","Five or more","None, I wake up myself"]'),
    ('know_me', 'What do I hate most in meetings?', '["Running late","No agenda","Cameras on","Reply-all people"]'),
    ('know_me', 'Where would I sit in a cinema?', '["Front row","Middle","Last row","Aisle seat"]'),
    ('know_me', 'Which sweet can I never say no to?', '["Gulab jamun","Rasgulla","Kaju katli","Chocolate"]'),
    ('know_me', 'My favourite cricketer?', '["Sachin","Dhoni","Virat","I don''t follow cricket"]'),
    ('know_me', 'How do I reply to messages?', '["Instantly","After an hour","Next day","Voice notes"]'),
    ('know_me', 'What would I buy with a surprise bonus?', '["Gadget","Trip","Save it","Clothes"]'),
    ('know_me', 'My phone battery is usually at?', '["Above 80%","Around 50%","Below 20%","Always charging"]'),
    ('know_me', 'What kind of pet would I keep?', '["Dog","Cat","Fish","No pets"]'),
    ('know_me', 'Which chai do I like?', '["Kadak","Adrak wali","Elaichi","No chai for me"]'),
    ('know_me', 'How do I handle stress?', '["Eat","Sleep","Music","Talk to a dost"]'),
    ('know_me', 'My favourite season?', '["Summer","Monsoon","Winter","Spring"]'),
    ('know_me', 'What do I do when I am bored at work?', '["Scroll my phone","Chai break","Chat with a dost","Actually work"]'),
    ('know_me', 'Which street food do I love most?', '["Pani puri","Pav bhaji","Chole bhature","Momos"]'),
    ('know_me', 'What would my dream job be?', '["Travel vlogger","Chef","Cricketer","Exactly my job"]'),
    ('know_me', 'How do I pack for a trip?', '["A week early","The night before","An hour before","Someone packs for me"]'),
    ('know_me', 'Which app do I open the most?', '["WhatsApp","Instagram","YouTube","Work email"]'),
    ('know_me', 'My karaoke song?', '["Tujhe dekha toh","Chaiyya chaiyya","Kal ho na ho","I hide during karaoke"]');
