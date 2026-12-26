package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	dto "github.com/lemondseven/girl-band-oshi-server/internal/dto/common"
	gamesdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/games"
)

type GameHandler struct {
	gameService domain.GameService
}

func (g GameHandler) Create(ctx *gin.Context) {
	step, err := g.gameService.Create(ctx.Request.Context())
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, &dto.ResponseSuccess[gamesdto.GameStep]{Code: http.StatusCreated, Message: "OK", Data: step})
}

func (g GameHandler) Get(ctx *gin.Context) {
	step, err := g.gameService.Get(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, &dto.ResponseSuccess[gamesdto.GameStep]{Code: http.StatusOK, Message: "OK", Data: step})
}

func (g GameHandler) Answer(ctx *gin.Context) {
	var req gamesdto.AnswerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, &dto.ResponseError[any]{
			Code: http.StatusBadRequest, Message: "number is required and answer must be yes, no, or maybe",
		})
		return
	}

	step, err := g.gameService.Answer(ctx.Request.Context(), ctx.Param("id"), req.Number, domain.Answer(req.Answer))
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, &dto.ResponseSuccess[gamesdto.GameStep]{Code: http.StatusOK, Message: "OK", Data: step})
}

func (g GameHandler) Feedback(ctx *gin.Context) {
	var req gamesdto.FeedbackRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, &dto.ResponseError[any]{
			Code: http.StatusBadRequest, Message: "correct must be true or false",
		})
		return
	}

	step, err := g.gameService.Feedback(ctx.Request.Context(), ctx.Param("id"), *req.Correct)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, &dto.ResponseSuccess[gamesdto.GameStep]{Code: http.StatusOK, Message: "OK", Data: step})
}

func (g GameHandler) Reveal(ctx *gin.Context) {
	var req gamesdto.RevealRequest
	err := ctx.ShouldBindJSON(&req)
	req.Name = strings.TrimSpace(req.Name)
	req.Band = strings.TrimSpace(req.Band)
	if err != nil || (req.CharacterId > 0) == (req.Name != "") {
		ctx.JSON(http.StatusBadRequest, &dto.ResponseError[any]{
			Code: http.StatusBadRequest, Message: "send either character_id or name (max 100 characters)",
		})
		return
	}

	result, err := g.gameService.Reveal(ctx.Request.Context(), ctx.Param("id"), req)
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, &dto.ResponseSuccess[gamesdto.RevealResult]{Code: http.StatusOK, Message: "OK", Data: result})
}

func (g GameHandler) Characters(ctx *gin.Context) {
	characters, err := g.gameService.Characters(ctx.Request.Context())
	if err != nil {
		respondError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, &dto.ResponseSuccess[[]gamesdto.CharacterOption]{Code: http.StatusOK, Message: "OK", Data: &characters})
}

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

func NewGames(gameService domain.GameService) *GameHandler {
	return &GameHandler{
		gameService: gameService,
	}
}
