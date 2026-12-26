package router

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"github.com/lemondseven/girl-band-oshi-server/internal/engine"
	handler "github.com/lemondseven/girl-band-oshi-server/internal/handlers"
	"github.com/lemondseven/girl-band-oshi-server/internal/service"
)

func Setup(sqlDb *sql.DB, engine *engine.Engine) *gin.Engine {
	r := gin.Default()
	r.SetTrustedProxies([]string{
		"127.0.0.1",
	})

	gameService := service.NewGames(sqlDb, engine)
	characterService := service.NewCharacters(sqlDb)
	bandService := service.NewBands(sqlDb)

	r.GET("/", handler.Health)
	GamesRouter(r, gameService)
	CharactersRouter(r, characterService)
	BandsRouter(r, bandService)

	return r
}
