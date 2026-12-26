package service

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/lemondseven/girl-band-oshi-server/internal/database"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	bandsdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/bands"
)

type bandService struct {
	q *database.Queries
}

func (b *bandService) GetList(ctx context.Context, name string, showMembers bool) ([]bandsdto.Band, error) {
	rows, err := b.q.ListBands(ctx, name)
	if err != nil {
		return nil, err
	}

	result := make([]bandsdto.Band, 0)

	for _, row := range rows {
		band := bandsdto.Band{
			Id:            row.ID,
			Name:          row.Name,
			FranchiseName: row.FranchiseName,
		}
		if showMembers {
			if err := json.Unmarshal(row.Members, &band.Members); err != nil {
				return nil, err
			}
		}
		result = append(result, band)
	}

	return result, nil
}

func NewBands(db *sql.DB) domain.BandService {
	return &bandService{
		q: database.New(db),
	}
}
