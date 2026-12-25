package service

import (
	"context"

	"github.com/lemondseven/girl-band-oshi-server/internal/database"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
)

type gameService struct {
	db *database.Queries
}

func (g *gameService) Create(ctx context.Context)   {}
func (g *gameService) Get(ctx context.Context)      {}
func (g *gameService) Answer(ctx context.Context)   {}
func (g *gameService) Feedback(ctx context.Context) {}
func (g *gameService) Reveal(ctx context.Context)   {}

func NewGames(db *database.Queries) domain.GameService {
	return &gameService{
		db: db,
	}
}
