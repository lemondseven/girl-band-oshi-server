-- name: ListBands :many
SELECT
  b.id,
  b.name,
  f.name AS franchise_name,
  COALESCE(
    jsonb_agg(
      jsonb_build_object(
        'id', c.id,
        'name', c.name,
        'img_url', c.img_url
      ) ORDER BY c.name
    ) FILTER (WHERE c.id IS NOT NULL),
    '[]'
  )::jsonb AS members
FROM bands b
JOIN franchises f ON f.id = b.franchise_id
LEFT JOIN characters c ON c.band_id = b.id
WHERE b.name ILIKE '%' || sqlc.arg(name)::text || '%'
GROUP BY b.id, b.name, f.name
ORDER BY f.name DESC, b.name ASC;
