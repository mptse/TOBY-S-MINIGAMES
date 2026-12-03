DROP INDEX IF EXISTS idx_match_history_player_client_match;

ALTER TABLE match_history
    DROP COLUMN IF EXISTS client_match_id;

ALTER TABLE players
    DROP COLUMN IF EXISTS token_version,
    ALTER COLUMN avatar_path TYPE VARCHAR(255);
