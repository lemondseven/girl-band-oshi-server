package domain

import (
	"context"

	bandsdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/bands"
)

type BandService interface {
	GetList(ctx context.Context, name string, showMembers bool) ([]bandsdto.Band, error)
}
