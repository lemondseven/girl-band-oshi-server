package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	handler "github.com/lemondseven/girl-band-oshi-server/internal/handlers"
)

func BandsRouter(r *gin.Engine, bandService domain.BandService) {
	b := handler.NewBand(bandService)

	band := r.Group("/bands")
	{
		band.GET("", b.GetList)
	}
}
