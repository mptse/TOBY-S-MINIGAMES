-- Revierte el índice único de nickname y la columna display_name

DROP INDEX IF EXISTS idx_players_nickname_unique;

ALTER TABLE players
    DROP COLUMN IF EXISTS display_name;
