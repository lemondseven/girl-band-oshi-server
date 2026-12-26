package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	dto "github.com/lemondseven/girl-band-oshi-server/internal/dto/common"
)

type CharacterHandler struct {
	characterService domain.CharacterService
}

func (c CharacterHandler) GetById(ctx *gin.Context) {
	ctx.JSON(http.StatusNotImplemented, dto.ResponseSuccess[any]{
		Code:    http.StatusNotImplemented,
		Message: "Work In Progress",
		Data:    nil,
	})
}

func (c CharacterHandler) GetList(ctx *gin.Context) {
	ctx.JSON(http.StatusNotImplemented, dto.ResponseSuccess[any]{
		Code:    http.StatusNotImplemented,
		Message: "Work In Progress",
		Data:    nil,
	})
}

func NewCharacter(characterService domain.CharacterService) *CharacterHandler {
	return &CharacterHandler{
		characterService: characterService,
	}
}
