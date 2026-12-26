-- name: ListCharacters :many
SELECT id, band_id, name, img_url FROM characters ORDER BY id;

-- name: ListQuestions :many
SELECT av.id, av.attribute_id, av.label, av.custom_text, a.template
  FROM attribute_values av
  JOIN attributes a ON a.id = av.attribute_id
  ORDER BY av.id;

-- name: ListCharacterFacts :many
SELECT cv.character_id, av.attribute_id, cv.value_id, cv.is_ambiguous
  FROM character_values cv
  JOIN attribute_values av ON av.id = cv.value_id
  UNION ALL
SELECT c.id AS character_id, av.attribute_id, bv.value_id, bv.is_ambiguous
  FROM band_values bv
  JOIN characters c ON c.band_id = bv.band_id
  JOIN attribute_values av ON av.id = bv.value_id;

-- name: ListCharacterOptions :many
SELECT 
	c.id, 
	c.name, 
	c.img_url,
  b.id as band_id,
  b.name as band_name,
	f.id as franchise_id,
	f.name as franchise_name,
	c.created_at 
FROM characters c 
JOIN bands b ON b.id = c.band_id
JOIN franchises f ON f.id = b.franchise_id
WHERE c.name ILIKE '%' || sqlc.arg(name)::text || '%'
ORDER BY b.name, f.name;

-- name: GetCharacter :one
SELECT 
	c.id, 
	c.name, 
	c.img_url,
  b.id as band_id,
  b.name as band_name,
	f.id as franchise_id,
	f.name as franchise_name,
	c.created_at 
FROM characters c 
JOIN bands b ON b.id = c.band_id
JOIN franchises f ON f.id = b.franchise_id 
WHERE c.id = $1;


