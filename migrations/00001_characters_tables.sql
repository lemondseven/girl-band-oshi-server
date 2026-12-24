-- +goose Up
CREATE TABLE franchises (
  id          INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name        TEXT NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE bands (
  id            INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  franchise_id  INTEGER NOT NULL REFERENCES franchises(id),
  name          TEXT NOT NULL,
  is_npc        BOOLEAN NOT NULL DEFAULT false,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE characters (
  id          INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  band_id     INTEGER NOT NULL REFERENCES bands(id),
  name        TEXT NOT NULL,
  img_url     TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE attributes (
  id        INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  key       TEXT NOT NULL UNIQUE, -- hair color
  level     TEXT NOT NULL CHECK (level IN ('character', 'band')),
  template  TEXT NOT NULL,        -- ex. 'Is the hair color {value}?'
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE attribute_values (
  id            INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  attribute_id  INTEGER NOT NULL REFERENCES attributes(id),
  value         TEXT NOT NULL, 
  label         TEXT NOT NULL, 
  custom_text   TEXT,
  UNIQUE (attribute_id, value)
);


CREATE TABLE characters_values (
  character_id  INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
  value_id      INTEGER NOT NULL REFERENCES attribute_values(id),
  is_ambiguous  BOOLEAN NOT NULL DEFAULT false,
  PRIMARY KEY (character_id, value_id)
);

CREATE TABLE band_values (
  band_id      INTEGER NOT NULL REFERENCES bands(id) ON DELETE CASCADE,
  value_id     INTEGER NOT NULL REFERENCES attribute_values(id),
  is_ambiguous BOOLEAN NOT NULL DEFAULT false,
  PRIMARY KEY (band_id, value_id)
);



-- +goose Down
DROP TABLE band_values;
DROP TABLE characters_values;
DROP TABLE attribute_values;
DROP TABLE attribute;
DROP TABLE characters;
DROP TABLE bands;
DROP TABLE franchises;
