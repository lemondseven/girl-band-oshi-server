-- name: CreateGame :exec
INSERT INTO games (id) VALUES ($1);

-- name: GetGameForUpdate :one
SELECT * FROM games WHERE id = $1 FOR UPDATE;

-- name: ListAnswers :many
SELECT value_id, answer::TEXT AS answer
  FROM game_answers
  WHERE game_id = $1 AND answer IS NOT NULL
  ORDER BY position;

-- name: ListWrongGuesses :many
SELECT character_id, after_question
  FROM game_guesses
  WHERE game_id = $1 AND is_correct = false
  ORDER BY position;

-- name: AddQuestion :exec
INSERT INTO game_answers (game_id, position, value_id) VALUES ($1, $2, $3);

-- name: AnswerQuestion :execrows
UPDATE game_answers SET answer = $3
  WHERE game_id = $1 AND position = $2 AND answer IS NULL;

-- name: AddGuess :exec
INSERT INTO game_guesses (game_id, position, after_question, character_id)
VALUES ($1, $2, $3, $4);

-- name: SetGameStatus :exec
UPDATE games SET status = $2 WHERE id = $1;

-- name: AnswerGuess :one
UPDATE game_guesses SET is_correct = $2
  WHERE game_id = $1 AND is_correct IS NULL
  RETURNING position, character_id;

-- name: WinGame :exec
UPDATE games SET status = 'won', actual_id = $2 WHERE id = $1;

-- name: GetGameStep :one
SELECT g.status,
       ga.position AS question_number,
       COALESCE(av.custom_text, REPLACE(a.template, '{value}', av.label), '')::TEXT AS question_text,
       c.id AS character_id,
       c.name AS character_name
  FROM games g
  LEFT JOIN game_answers ga ON ga.game_id = g.id AND ga.answer IS NULL
  LEFT JOIN attribute_values av ON av.id = ga.value_id
  LEFT JOIN attributes a ON a.id = av.attribute_id
  LEFT JOIN game_guesses gg ON gg.game_id = g.id AND gg.is_correct IS NULL
  LEFT JOIN characters c ON c.id = gg.character_id
  WHERE g.id = $1;

-- name: RevealGame :execrows
UPDATE games SET actual_id = $2, suggested_name = $3, suggested_band = $4
  WHERE id = $1 AND status = 'lost' AND actual_id IS NULL AND suggested_name IS NULL;

-- name: ListRecap :many
WITH facts AS (
  SELECT cv.value_id, av.attribute_id, cv.is_ambiguous
    FROM character_values cv
    JOIN attribute_values av ON av.id = cv.value_id
    WHERE cv.character_id = @character_id
  UNION ALL
  SELECT bv.value_id, av.attribute_id, bv.is_ambiguous
    FROM characters c
    JOIN band_values bv ON bv.band_id = c.band_id
    JOIN attribute_values av ON av.id = bv.value_id
    WHERE c.id = @character_id
)
SELECT ga.position,
       COALESCE(av.custom_text, REPLACE(a.template, '{value}', av.label))::TEXT AS question_text,
       ga.answer::TEXT AS answer,
       (CASE
         WHEN f.is_ambiguous THEN 'maybe'
         WHEN f.value_id IS NOT NULL THEN 'yes'
         WHEN EXISTS (SELECT 1 FROM facts WHERE facts.attribute_id = av.attribute_id) THEN 'no'
         ELSE ''
       END)::TEXT AS expected
  FROM game_answers ga
  JOIN attribute_values av ON av.id = ga.value_id
  JOIN attributes a ON a.id = av.attribute_id
  LEFT JOIN facts f ON f.value_id = av.id
  WHERE ga.game_id = @game_id AND ga.answer IS NOT NULL
  ORDER BY ga.position;

-- name: DeleteUnfinishedGames :execrows
DELETE FROM games
  WHERE status = 'playing' AND created_at < now() - INTERVAL '3 days';
