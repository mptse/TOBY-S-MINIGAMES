-- Agrega display_name para conservar estilos y garantiza unicidad canónica de nickname

ALTER TABLE players
    ADD COLUMN IF NOT EXISTS display_name VARCHAR(100);

WITH ranked AS (
    SELECT
        player_id,
        TRIM(nickname) AS clean_display,
        LOWER(TRIM(nickname)) AS base_canonical,
        ROW_NUMBER() OVER (PARTITION BY LOWER(TRIM(nickname)) ORDER BY player_id) AS rn
    FROM players
)
UPDATE players p
SET
    display_name = COALESCE(NULLIF(p.display_name, ''), NULLIF(r.clean_display, ''), 'player_' || LEFT(p.player_id::text, 6)),
    nickname = CASE
        WHEN r.base_canonical = '' THEN 'player_' || LEFT(p.player_id::text, 6)
        WHEN r.rn = 1 THEN r.base_canonical
        ELSE r.base_canonical || '_' || LEFT(p.player_id::text, 4)
    END
FROM ranked r
WHERE p.player_id = r.player_id;

ALTER TABLE players
    ALTER COLUMN display_name SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_players_nickname_unique
    ON players (nickname);
