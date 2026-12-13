-- Second fresh start, before the new games go out to everyone. Games,
-- results, reactions, replies, recaps, credits, coupons, feed, streaks,
-- invites, theme packs (including "Our questions" decks) and custom
-- rewards are cleared. Players, their friendships, sign-ins, alert
-- settings and devices stay.
DELETE FROM challenge_reactions;
DELETE FROM challenge_replies;
DELETE FROM game_results;
DELETE FROM recaps;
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
