-- Endurecimiento de seguridad: revocacion de JWT (token_version), longitud de avatar_path e idempotencia de partidas

ALTER TABLE players
    ADD COLUMN IF NOT EXISTS token_version INT NOT NULL DEFAULT 1 CHECK (token_version >= 1),
    ALTER COLUMN avatar_path TYPE VARCHAR(500);

ALTER TABLE match_history
    ADD COLUMN IF NOT EXISTS client_match_id VARCHAR(100);

CREATE UNIQUE INDEX IF NOT EXISTS idx_match_history_player_client_match
    ON match_history (player_id, client_match_id)
    WHERE client_match_id IS NOT NULL;
