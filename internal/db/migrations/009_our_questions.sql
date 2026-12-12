-- "Our questions": each pair gets one deck per question game that holds
-- the questions they wrote themselves. It is a pack marked custom: always
-- approved, free, and not counted in the daily theme pack limit.
ALTER TABLE packs ADD COLUMN custom INTEGER NOT NULL DEFAULT 0;
CREATE UNIQUE INDEX packs_custom ON packs(user_a, user_b, game) WHERE custom = 1;
