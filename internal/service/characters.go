package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lemondseven/girl-band-oshi-server/internal/database"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	charactersdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/characters"
)

type characterService struct {
	db *sql.DB
	q  *database.Queries
}

func (c *characterService) GetById(ctx context.Context, characterId int32) (*charactersdto.Character, error) {
	row, err := c.q.GetCharacter(ctx, characterId)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrCharacterNotFound
	}
	if err != nil {
		return nil, err
	}

	return &charactersdto.Character{
		Id:     row.ID,
		Name:   row.Name,
		ImgUrl: &row.ImgUrl.String,
		Band: charactersdto.CharacterObject{
			Id:   row.BandID,
			Name: row.BandName,
		},
		Franchise: charactersdto.CharacterObject{
			Id:   row.FranchiseID,
			Name: row.FranchiseName,
		},
	}, nil
}

func (c *characterService) GetList(ctx context.Context, name string) ([]charactersdto.Character, error) {
	rows, err := c.q.ListCharacterOptions(ctx, name)

	if err != nil {
		return nil, err
	}

	result := make([]charactersdto.Character, 0)

	for _, row := range rows {
		result = append(result, charactersdto.Character{
			Id:     row.ID,
			Name:   row.Name,
			ImgUrl: &row.ImgUrl.String,
			Band: charactersdto.CharacterObject{
				Id:   row.BandID,
				Name: row.BandName,
			},
			Franchise: charactersdto.CharacterObject{
				Id:   row.FranchiseID,
				Name: row.FranchiseName,
			},
		})
	}

	return result, nil
}

func NewCharacters(db *sql.DB) domain.CharacterService {
	return &characterService{
		db: db,
		q:  database.New(db),
	}
}
