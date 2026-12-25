package domain

import (
	"context"

	gamesdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/games"
)

type Answer string

const (
	AnswerYes   Answer = "yes"
	AnswerNo    Answer = "no"
	AnswerMaybe Answer = "maybe"
)

type GameService interface {
	Create(ctx context.Context) (*gamesdto.GameStep, error)
	Get(ctx context.Context, gameId string) (*gamesdto.GameStep, error)
	Answer(ctx context.Context, gameId string, answer Answer) (*gamesdto.GameStep, error)
	Feedback(ctx context.Context, gameId string, correct bool) (*gamesdto.GameStep, error)
	Reveal(ctx context.Context, gameId string, characterId int32) error
}
