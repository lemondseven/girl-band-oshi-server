package service

import (
	"context"
	"database/sql"

	"github.com/lemondseven/girl-band-oshi-server/internal/database"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
)

type characterService struct {
	db *sql.DB
	q  *database.Queries
}

func (c *characterService) GetById(ctx context.Context, characterId int32) {}

func (c *characterService) GetList(ctx context.Context) {}

func NewCharacters(db *sql.DB) domain.CharacterService {
	return &characterService{
		db: db,
		q:  database.New(db),
	}
}
