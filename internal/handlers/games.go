package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
)

type GameHandler struct {
	gameService domain.GameService
}

func NewGames(gameService domain.GameService) *GameHandler {
	return &GameHandler{
		gameService: gameService,
	}
}

func (g GameHandler) Create(ctx *gin.Context)   {}
func (g GameHandler) Get(ctx *gin.Context)      {}
func (g GameHandler) Answer(ctx *gin.Context)   {}
func (g GameHandler) Feedback(ctx *gin.Context) {}
func (g GameHandler) Reveal(ctx *gin.Context)   {}
