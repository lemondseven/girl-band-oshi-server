package domain

import (
	"context"
	"errors"

	charactersdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/characters"
)

type CharacterService interface {
	GetById(ctx context.Context, characterId int32) (*charactersdto.Character, error)
	GetList(ctx context.Context, name string) ([]charactersdto.Character, error)
}

var (
	ErrCharacterNotFound = errors.New("character not found")
)
