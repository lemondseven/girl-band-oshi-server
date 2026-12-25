-- +goose Up
CREATE TABLE games (
  id          TEXT PRIMARY KEY,
  status      TEXT NOT NULL DEFAULT 'playing'
                CHECK (status IN ('playing', 'won', 'lost')),
  actual_id   INTEGER REFERENCES characters(id),
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE game_answers (
  game_id   TEXT NOT NULL REFERENCES games(id) ON DELETE CASCADE,
  position  INTEGER NOT NULL CHECK (position > 0),
  value_id  INTEGER NOT NULL REFERENCES attribute_values(id),
  answer    TEXT CHECK (answer IN ('yes', 'no', 'maybe')),
  PRIMARY KEY (game_id, position),
  UNIQUE (game_id, value_id)
);

CREATE TABLE game_guesses (
  game_id         TEXT NOT NULL REFERENCES games(id) ON DELETE CASCADE,
  position        INTEGER NOT NULL CHECK (position BETWEEN 1 AND 3),
  after_question  INTEGER NOT NULL CHECK (after_question >= 0),
  character_id    INTEGER NOT NULL REFERENCES characters(id),
  is_correct      BOOLEAN,
  PRIMARY KEY (game_id, position),
  UNIQUE (game_id, character_id)
);

-- +goose Down
DROP TABLE game_guesses;
DROP TABLE game_answers;
DROP TABLE games;
