package main

import (
	"context"
	"log"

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
	engine, err := engine.Load(context.Background(), database.New(sqlDb))

	if cfg.AppEnv == "production" {
		// * Do logic for production
		gin.SetMode(gin.ReleaseMode)
	}

	if err != nil {
		log.Fatal("failed to load engine: ", err)
	}

	r := router.Setup(sqlDb, engine, cfg.CorsOrigins)

	log.Printf("Server is running on port %s", cfg.AppPort)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
