package service

import (
	"context"
	"database/sql"

	"github.com/lemondseven/girl-band-oshi-server/internal/database"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	gamesdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/games"
	"github.com/lemondseven/girl-band-oshi-server/internal/engine"
)

type gameService struct {
	db     *sql.DB
	q      *database.Queries
	engine *engine.Engine
}

func (g *gameService) Create(ctx context.Context) (*gamesdto.GameStep, error) {
	return nil, nil
}

func (g *gameService) Get(ctx context.Context, gameId string) (*gamesdto.GameStep, error) {
	return nil, nil
}

func (g *gameService) Answer(ctx context.Context, gameId string, answer domain.Answer) (*gamesdto.GameStep, error) {
	return nil, nil
}

func (g *gameService) Feedback(ctx context.Context, gameId string, correct bool) (*gamesdto.GameStep, error) {
	return nil, nil
}

func (g *gameService) Reveal(ctx context.Context, gameId string, characterId int32) error {
	return nil
}

func NewGames(db *sql.DB, engine *engine.Engine) domain.GameService {
	return &gameService{
		db:     db,
		q:      database.New(db),
		engine: engine,
	}
}
