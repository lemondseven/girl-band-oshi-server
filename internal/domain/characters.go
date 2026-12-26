package domain

import "context"

type CharacterService interface {
	GetById(ctx context.Context, characterId int32)
	GetList(ctx context.Context)
}
