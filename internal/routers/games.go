package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	handler "github.com/lemondseven/girl-band-oshi-server/internal/handlers"
	middleware "github.com/lemondseven/girl-band-oshi-server/internal/middlewares"
)

func GamesRouter(r *gin.Engine, gameService domain.GameService) {
	g := handler.NewGames(gameService)

	games := r.Group("/games")
	{
		games.POST("", middleware.RateLimit(10, time.Minute), g.Create)
		games.GET("/:id", g.Get)
		games.POST("/:id/answers", g.Answer)
		games.POST("/:id/feedback", g.Feedback)
		games.POST("/:id/reveal", g.Reveal)
	}
}
