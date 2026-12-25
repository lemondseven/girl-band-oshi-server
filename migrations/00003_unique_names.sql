-- +goose Up
ALTER TABLE franchises ADD CONSTRAINT franchises_name_key UNIQUE (name);
ALTER TABLE bands ADD CONSTRAINT bands_name_key UNIQUE (name);
ALTER TABLE characters ADD CONSTRAINT characters_band_id_name_key UNIQUE (band_id, name);

-- +goose Down
ALTER TABLE characters DROP CONSTRAINT characters_band_id_name_key;
ALTER TABLE bands DROP CONSTRAINT bands_name_key;
ALTER TABLE franchises DROP CONSTRAINT franchises_name_key;