-- +goose Up
ALTER TABLE games
  ADD COLUMN suggested_name TEXT CHECK (char_length(suggested_name) BETWEEN 1 AND 100),
  ADD COLUMN suggested_band TEXT CHECK (char_length(suggested_band) BETWEEN 1 AND 100);

-- +goose Down
ALTER TABLE games
  DROP COLUMN suggested_band,
  DROP COLUMN suggested_name;
