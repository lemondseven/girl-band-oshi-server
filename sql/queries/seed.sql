-- name: UpsertAttribute :one
INSERT INTO attributes (key, level, template)
VALUES ($1, $2, $3)
ON CONFLICT (key) DO UPDATE SET level = EXCLUDED.level, template = EXCLUDED.template
RETURNING id;

-- name: UpsertAttributeValue :one
INSERT INTO attribute_values (attribute_id, value, label, custom_text)
VALUES ($1, $2, $3, $4)
ON CONFLICT (attribute_id, value) DO UPDATE SET label = EXCLUDED.label, custom_text = EXCLUDED.custom_text
RETURNING id;

-- name: UpsertFranchise :one
INSERT INTO franchises (name) VALUES ($1)
ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
RETURNING id;

-- name: UpsertBand :one
INSERT INTO bands (franchise_id, name, is_npc)
VALUES ($1, $2, $3)
ON CONFLICT (name) DO UPDATE SET franchise_id = EXCLUDED.franchise_id, is_npc = EXCLUDED.is_npc
RETURNING id;

-- name: UpsertCharacter :one
INSERT INTO characters (band_id, name)
VALUES ($1, $2)
ON CONFLICT (band_id, name) DO UPDATE SET name = EXCLUDED.name
RETURNING id;

-- name: DeleteBandValues :exec
DELETE FROM band_values WHERE band_id = $1;

-- name: AddBandValue :exec
INSERT INTO band_values (band_id, value_id, is_ambiguous) VALUES ($1, $2, $3);

-- name: DeleteCharacterValues :exec
DELETE FROM character_values WHERE character_id = $1;

-- name: AddCharacterValue :exec
INSERT INTO character_values (character_id, value_id, is_ambiguous) VALUES ($1, $2, $3);
