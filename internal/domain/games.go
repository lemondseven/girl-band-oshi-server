package domain

import (
	"context"
)

type GameService interface {
	Create(ctx context.Context)
	Get(ctx context.Context)
	Answer(ctx context.Context)
	Feedback(ctx context.Context)
	Reveal(ctx context.Context)
}
