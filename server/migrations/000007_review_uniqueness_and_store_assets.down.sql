DROP INDEX IF EXISTS idx_game_reviews_player_game;

UPDATE items
SET metadata = metadata - 'available'
WHERE categoria_slug IN ('frame', 'theme');

UPDATE items
SET metadata = jsonb_set(metadata, '{asset_path}', '"avatar_toby_gold.png"')
WHERE item_name = 'Toby Dorado';

UPDATE items
SET metadata = jsonb_set(metadata, '{asset_path}', '"avatar_toby_space.png"')
WHERE item_name = 'Toby Espacial';
