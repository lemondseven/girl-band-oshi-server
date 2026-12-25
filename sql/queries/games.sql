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
