package main

import (
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	config "github.com/lemondseven/girl-band-oshi-server/internal/configs"
	connection "github.com/lemondseven/girl-band-oshi-server/internal/connections"
	"github.com/lemondseven/girl-band-oshi-server/internal/database"
	"github.com/lemondseven/girl-band-oshi-server/internal/engine"
	router "github.com/lemondseven/girl-band-oshi-server/internal/routers"
)

func main() {
	cfg := config.Load()
	sqlDb := connection.Database(cfg.DbUrl)
	queries := database.New(sqlDb)
	engine, err := engine.Load(context.Background(), queries)

	if cfg.AppEnv == "production" {
		// * Do logic for production
		gin.SetMode(gin.ReleaseMode)
	}

	if err != nil {
		log.Fatal("failed to load engine: ", err)
	}

	go func() {
		wib := time.FixedZone("WIB", 7*60*60)
		for {
			now := time.Now().In(wib)
			next := time.Date(now.Year(), now.Month(), now.Day(), 5, 0, 0, 0, wib)
			if !next.After(now) {
				next = next.AddDate(0, 0, 1)
			}
			time.Sleep(time.Until(next))

			deleted, err := queries.DeleteUnfinishedGames(context.Background())
			if err != nil {
				log.Print("failed to delete unfinished games: ", err)
				continue
			}
			log.Printf("deleted %d unfinished games", deleted)
		}
	}()

	r := router.Setup(sqlDb, engine, cfg.CorsOrigins)

	log.Printf("Server is running on port %s", cfg.AppPort)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
