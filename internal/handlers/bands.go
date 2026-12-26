package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	bandsdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/bands"
	dto "github.com/lemondseven/girl-band-oshi-server/internal/dto/common"
)

type BandHandler struct {
	bandService domain.BandService
}

func (b BandHandler) GetList(ctx *gin.Context) {
	name := strings.TrimSpace(ctx.Query("name"))
	showMembers := ctx.Query("show_members") == "true"

	bands, err := b.bandService.GetList(ctx.Request.Context(), name, showMembers)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, &dto.ResponseSuccess[[]bandsdto.Band]{
		Code:    http.StatusOK,
		Message: "OK",
		Data:    &bands,
	})
}

func NewBand(bandService domain.BandService) *BandHandler {
	return &BandHandler{
		bandService: bandService,
	}
}
