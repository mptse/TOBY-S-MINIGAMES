ALTER TABLE games
    DROP COLUMN IF EXISTS bundle_url,
    ALTER COLUMN thumbnail_slug TYPE VARCHAR(255);
