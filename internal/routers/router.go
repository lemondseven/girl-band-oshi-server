package router

import (
	"github.com/gin-gonic/gin"

	"github.com/lemondseven/girl-band-oshi-server/internal/database"
	handler "github.com/lemondseven/girl-band-oshi-server/internal/handlers"
	"github.com/lemondseven/girl-band-oshi-server/internal/service"
)

func Setup(dbConn *database.Queries) *gin.Engine {
	r := gin.Default()
	r.SetTrustedProxies([]string{
		"127.0.0.1",
	})

	gameService := service.NewGames(dbConn)

	r.GET("/", handler.Health)
	GamesRouter(r, gameService)

	return r
}
