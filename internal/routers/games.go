package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	handler "github.com/lemondseven/girl-band-oshi-server/internal/handlers"
)

func GamesRouter(r *gin.Engine, gameService domain.GameService) {
	g := handler.NewGames(gameService)

	games := r.Group("/games")
	{
		games.POST("", g.Create)
		games.GET("/:id", g.Get)
		games.POST("/:id/answers", g.Answer)
		games.POST("/:id/feedback", g.Feedback)
		games.POST("/:id/reveal", g.Reveal)
	}
}
