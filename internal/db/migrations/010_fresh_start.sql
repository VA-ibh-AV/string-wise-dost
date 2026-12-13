-- Fresh start with the new, lower credit amounts: every reward and dare
-- costs at least 20 (the Cookie too). Games, credits, coupons, feed,
-- streaks, theme packs and custom rewards are cleared. Players, their
-- friendships, sign-ins, alert settings and devices stay.
UPDATE rewards SET cost = 20 WHERE kind = 'cookie' AND user_a IS NULL;

DELETE FROM moment_reactions;
DELETE FROM moments;
DELETE FROM coupons;
DELETE FROM credit_ledger;
DELETE FROM notify_queue;
DELETE FROM notify_log;
DELETE FROM prompt_seen;
DELETE FROM drawings;   -- the files are removed by the next cleanup run
DELETE FROM invites;
DELETE FROM challenges;
DELETE FROM pair_days;
DELETE FROM streak_events;
DELETE FROM rewards WHERE kind = 'custom';
DELETE FROM prompts WHERE pack_id IS NOT NULL;
DELETE FROM packs;
UPDATE users SET credits = 0;
