WITH ranked_reviews AS (
    SELECT
        review_id,
        ROW_NUMBER() OVER (
            PARTITION BY player_id, game_id
            ORDER BY created_at DESC, review_id DESC
        ) AS duplicate_number
    FROM game_reviews
)
DELETE FROM game_reviews
WHERE review_id IN (
    SELECT review_id
    FROM ranked_reviews
    WHERE duplicate_number > 1
);

CREATE UNIQUE INDEX idx_game_reviews_player_game
    ON game_reviews (player_id, game_id);

UPDATE items
SET metadata = jsonb_set(metadata, '{asset_path}', '"store/toby-gold.png"')
WHERE item_name = 'Toby Dorado';

UPDATE items
SET metadata = jsonb_set(metadata, '{asset_path}', '"store/toby-space.png"')
WHERE item_name = 'Toby Espacial';

UPDATE items
SET metadata = jsonb_set(metadata, '{available}', 'false'::jsonb, true)
WHERE categoria_slug IN ('frame', 'theme');
