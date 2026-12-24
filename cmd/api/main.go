package main

import (
	"log"

	"github.com/gin-gonic/gin"
	config "github.com/lemondseven/girl-band-oshi-server/internal/configs"
	connection "github.com/lemondseven/girl-band-oshi-server/internal/connections"
	"github.com/lemondseven/girl-band-oshi-server/internal/database"
	router "github.com/lemondseven/girl-band-oshi-server/internal/routers"
)

func main() {
	cfg := config.Load()
	sqlDb := connection.Database(cfg.DbUrl)
	dbConn := database.New(sqlDb)

	if cfg.AppEnv == "production" {
		// * Do logic for production
		gin.SetMode(gin.ReleaseMode)
	}

	r := router.Setup(dbConn)

	log.Printf("Server is running on port %s", cfg.AppPort)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
