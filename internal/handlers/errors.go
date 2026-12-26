package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	dto "github.com/lemondseven/girl-band-oshi-server/internal/dto/common"
)

func respondError(ctx *gin.Context, err error) {
	code, message := http.StatusInternalServerError, "internal server error"
	switch {
	case errors.Is(err, domain.ErrGameNotFound):
		code, message = http.StatusNotFound, err.Error()
	case errors.Is(err, domain.ErrCharacterNotFound):
		code, message = http.StatusBadRequest, err.Error()
	case errors.Is(err, domain.ErrInvalidStep):
		code, message = http.StatusConflict, err.Error()
	default:
		log.Printf("%s %s: %v", ctx.Request.Method, ctx.FullPath(), err)
	}
	ctx.JSON(code, &dto.ResponseError[any]{Code: code, Message: message})
}
