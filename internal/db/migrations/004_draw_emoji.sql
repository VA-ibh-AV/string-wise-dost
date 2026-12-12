-- Steps 7 + 8: Scribble drawings, and starter lists for Scribble and
-- Emoji Guess. Tic-tac-toe needs no new tables (the board lives in the
-- challenge payload).

-- Scribble drawings, stored as files under the drawings folder.
-- challenge_id is set when the drawing is sent; before that only the
-- player who drew it can see it.
CREATE TABLE drawings (
    id           INTEGER PRIMARY KEY,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    file         TEXT    NOT NULL,  -- file name inside the drawings folder
    mime         TEXT    NOT NULL,
    bytes        INTEGER NOT NULL,
    challenge_id INTEGER REFERENCES challenges(id) ON DELETE SET NULL,
    created_at   INTEGER NOT NULL
);

-- Scribble: words that are fun to draw.
INSERT INTO prompts (game, text) VALUES
    ('scribble', 'Cricket bat'), ('scribble', 'Auto rickshaw'), ('scribble', 'Cup of chai'),
    ('scribble', 'Diya'), ('scribble', 'Mango'), ('scribble', 'Kite'),
    ('scribble', 'Samosa'), ('scribble', 'Pressure cooker'), ('scribble', 'Elephant'),
    ('scribble', 'Peacock'), ('scribble', 'Taj Mahal'), ('scribble', 'Umbrella'),
    ('scribble', 'Ceiling fan'), ('scribble', 'Laptop'), ('scribble', 'Coffee mug'),
    ('scribble', 'Bicycle'), ('scribble', 'Train'), ('scribble', 'Rangoli'),
    ('scribble', 'Lassi'), ('scribble', 'Banana'), ('scribble', 'Coconut tree'),
    ('scribble', 'Mobile phone'), ('scribble', 'Headphones'), ('scribble', 'Sunglasses'),
    ('scribble', 'Rocket'), ('scribble', 'Moon'), ('scribble', 'Rainbow'),
    ('scribble', 'Cat'), ('scribble', 'Dog'), ('scribble', 'Fish'),
    ('scribble', 'Butterfly'), ('scribble', 'Football'), ('scribble', 'Guitar'),
    ('scribble', 'Tabla'), ('scribble', 'Clock'), ('scribble', 'Key'),
    ('scribble', 'Lock'), ('scribble', 'House'), ('scribble', 'Tree'),
    ('scribble', 'Flower'), ('scribble', 'Sun'), ('scribble', 'Cloud'),
    ('scribble', 'Rain'), ('scribble', 'Ice cream'), ('scribble', 'Pizza'),
    ('scribble', 'Burger'), ('scribble', 'Glasses'), ('scribble', 'Book'),
    ('scribble', 'Pencil'), ('scribble', 'Scissors'), ('scribble', 'Balloon'),
    ('scribble', 'Gift box'), ('scribble', 'Camera'), ('scribble', 'Car'),
    ('scribble', 'Aeroplane'), ('scribble', 'Ship'), ('scribble', 'Mountain'),
    ('scribble', 'Snake'), ('scribble', 'Spider'), ('scribble', 'Lion'),
    ('scribble', 'Cow'), ('scribble', 'Jalebi'), ('scribble', 'Dosa');

-- Emoji Guess: Bollywood movies and songs. group_tag keeps the wrong
-- options of the same kind as the real one.
INSERT INTO prompts (game, text, group_tag) VALUES
    ('emoji_guess', 'Sholay', 'movie'), ('emoji_guess', 'Dilwale Dulhania Le Jayenge', 'movie'),
    ('emoji_guess', 'Lagaan', 'movie'), ('emoji_guess', '3 Idiots', 'movie'),
    ('emoji_guess', 'Kabhi Khushi Kabhie Gham', 'movie'), ('emoji_guess', 'Dangal', 'movie'),
    ('emoji_guess', 'Chak De! India', 'movie'), ('emoji_guess', 'Taare Zameen Par', 'movie'),
    ('emoji_guess', 'Zindagi Na Milegi Dobara', 'movie'), ('emoji_guess', 'Queen', 'movie'),
    ('emoji_guess', 'PK', 'movie'), ('emoji_guess', 'Bajrangi Bhaijaan', 'movie'),
    ('emoji_guess', 'Dil Chahta Hai', 'movie'), ('emoji_guess', 'Hera Pheri', 'movie'),
    ('emoji_guess', 'Andaz Apna Apna', 'movie'), ('emoji_guess', 'Munna Bhai M.B.B.S.', 'movie'),
    ('emoji_guess', 'Jab We Met', 'movie'), ('emoji_guess', 'Gully Boy', 'movie'),
    ('emoji_guess', 'Krrish', 'movie'), ('emoji_guess', 'Dhoom', 'movie'),
    ('emoji_guess', 'Om Shanti Om', 'movie'), ('emoji_guess', 'Kuch Kuch Hota Hai', 'movie'),
    ('emoji_guess', 'Bahubali', 'movie'), ('emoji_guess', 'Padman', 'movie'),
    ('emoji_guess', 'Toilet: Ek Prem Katha', 'movie'), ('emoji_guess', 'Golmaal', 'movie'),
    ('emoji_guess', 'Swades', 'movie'), ('emoji_guess', 'Rang De Basanti', 'movie'),
    ('emoji_guess', 'Mughal-e-Azam', 'movie'), ('emoji_guess', 'Mr. India', 'movie'),
    ('emoji_guess', 'Bhool Bhulaiyaa', 'movie'), ('emoji_guess', 'Stree', 'movie'),
    ('emoji_guess', 'Barfi!', 'movie'), ('emoji_guess', 'Piku', 'movie'),
    ('emoji_guess', 'Yeh Jawaani Hai Deewani', 'movie'), ('emoji_guess', 'Kal Ho Naa Ho', 'movie'),
    ('emoji_guess', 'Chennai Express', 'movie'), ('emoji_guess', 'Koi... Mil Gaya', 'movie'),
    ('emoji_guess', 'Jawan', 'movie'), ('emoji_guess', 'Pathaan', 'movie'),
    ('emoji_guess', 'Chaiyya Chaiyya', 'song'), ('emoji_guess', 'Kajra Re', 'song'),
    ('emoji_guess', 'Tujhe Dekha To', 'song'), ('emoji_guess', 'Lungi Dance', 'song'),
    ('emoji_guess', 'Chammak Challo', 'song'), ('emoji_guess', 'Sheila Ki Jawani', 'song'),
    ('emoji_guess', 'Munni Badnaam Hui', 'song'), ('emoji_guess', 'Gallan Goodiyaan', 'song'),
    ('emoji_guess', 'Kala Chashma', 'song'), ('emoji_guess', 'Badtameez Dil', 'song'),
    ('emoji_guess', 'London Thumakda', 'song'), ('emoji_guess', 'Senorita', 'song'),
    ('emoji_guess', 'Desi Girl', 'song'), ('emoji_guess', 'Balam Pichkari', 'song'),
    ('emoji_guess', 'Rang Barse', 'song'), ('emoji_guess', 'Ek Do Teen', 'song'),
    ('emoji_guess', 'Chaand Taare', 'song'), ('emoji_guess', 'Kabhi Kabhi Aditi', 'song'),
    ('emoji_guess', 'Dil Se Re', 'song'), ('emoji_guess', 'Mauja Hi Mauja', 'song');

INSERT INTO voice_lines (moment, text) VALUES
    ('drawing_fail', '{sender} ki drawing dekh ke Picasso bhi ro dega');
