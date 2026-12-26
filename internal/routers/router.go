package router

import (
	"database/sql"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/lemondseven/girl-band-oshi-server/internal/engine"
	handler "github.com/lemondseven/girl-band-oshi-server/internal/handlers"
	middleware "github.com/lemondseven/girl-band-oshi-server/internal/middlewares"
	"github.com/lemondseven/girl-band-oshi-server/internal/service"
)

func Setup(sqlDb *sql.DB, engine *engine.Engine, corsOrigins []string) *gin.Engine {
	r := gin.Default()
	r.SetTrustedProxies([]string{
		"127.0.0.1",
	})

	r.Use(middleware.Cors(corsOrigins))
	r.Use(middleware.RateLimit(120, time.Minute))

	gameService := service.NewGames(sqlDb, engine)
	characterService := service.NewCharacters(sqlDb)
	bandService := service.NewBands(sqlDb)

	r.GET("/", handler.Health)
	GamesRouter(r, gameService)
	CharactersRouter(r, characterService)
	BandsRouter(r, bandService)

	return r
}
