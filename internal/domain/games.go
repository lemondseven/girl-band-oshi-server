package domain

import (
	"context"
	"errors"

	gamesdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/games"
)

type Answer string

const (
	AnswerYes   Answer = "yes"
	AnswerNo    Answer = "no"
	AnswerMaybe Answer = "maybe"
)

var (
	ErrGameNotFound      = errors.New("game not found")
	ErrInvalidStep       = errors.New("invalid game step")
	ErrCharacterNotFound = errors.New("character not found")
)

type GameService interface {
	Create(ctx context.Context) (*gamesdto.GameStep, error)
	Get(ctx context.Context, gameId string) (*gamesdto.GameStep, error)
	Answer(ctx context.Context, gameId string, number int32, answer Answer) (*gamesdto.GameStep, error)
	Feedback(ctx context.Context, gameId string, correct bool) (*gamesdto.GameStep, error)
	Reveal(ctx context.Context, gameId string, req gamesdto.RevealRequest) (*gamesdto.RevealResult, error)
	Characters(ctx context.Context) ([]gamesdto.CharacterOption, error)
}
