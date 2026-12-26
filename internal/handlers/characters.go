package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	charactersdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/characters"
	dto "github.com/lemondseven/girl-band-oshi-server/internal/dto/common"
)

type CharacterHandler struct {
	characterService domain.CharacterService
}

func (c CharacterHandler) GetById(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &dto.ResponseError[any]{
			Code: http.StatusBadRequest, Message: "id must be a number",
		})
		return
	}

	ch, err := c.characterService.GetById(ctx.Request.Context(), int32(id))
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, &dto.ResponseSuccess[charactersdto.Character]{
		Code:    http.StatusOK,
		Message: "OK",
		Data:    ch,
	})
}

func (c CharacterHandler) GetList(ctx *gin.Context) {
	characters, err := c.characterService.GetList(ctx.Request.Context(), strings.TrimSpace(ctx.Query("name")))
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, &dto.ResponseSuccess[[]charactersdto.Character]{
		Code:    http.StatusOK,
		Message: "OK",
		Data:    &characters,
	})
}

func NewCharacter(characterService domain.CharacterService) *CharacterHandler {
	return &CharacterHandler{
		characterService: characterService,
	}
}
