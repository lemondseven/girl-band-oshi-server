package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/goccy/go-yaml"
	config "github.com/lemondseven/girl-band-oshi-server/internal/configs"
	connection "github.com/lemondseven/girl-band-oshi-server/internal/connections"
	"github.com/lemondseven/girl-band-oshi-server/internal/database"
)

type attributeSeed struct {
	Key      string `yaml:"key"`
	Level    string `yaml:"level"`
	Template string `yaml:"template"`
	Values   []struct {
		Value string `yaml:"value"`
		Text  string `yaml:"text"`
	} `yaml:"values"`
}

// * traits: attribute key -> list of values. A trailing "?" marks the value as ambiguous.
type traits map[string][]string

type franchiseSeed struct {
	Franchise string `yaml:"franchise"`
	Bands     []struct {
		Name       string `yaml:"name"`
		IsNpc      bool   `yaml:"is_npc"`
		Values     traits `yaml:"values"`
		Characters []struct {
			Name   string `yaml:"name"`
			Values traits `yaml:"values"`
		} `yaml:"characters"`
	} `yaml:"bands"`
}

type seeder struct {
	q        *database.Queries
	valueIDs map[string]int32 // * "character/hair_color/pink" -> id
}

func main() {
	ctx := context.Background()
	db := connection.Database(config.Load().DbUrl)
	defer db.Close()

	if err := run(ctx, db); err != nil {
		log.Fatal("seed failed: ", err)
	}
	log.Println("seed done")
}

func run(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	s := &seeder{q: database.New(db).WithTx(tx), valueIDs: map[string]int32{}}
	if err := s.attributes(ctx, "seeds/attributes.yaml"); err != nil {
		return err
	}

	files, err := filepath.Glob("seeds/franchises/*.yaml")
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := s.franchise(ctx, file); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return tx.Commit()
}

func (s *seeder) attributes(ctx context.Context, file string) error {
	var attrs []attributeSeed
	if err := readYAML(file, &attrs); err != nil {
		return err
	}
	for _, a := range attrs {
		attrID, err := s.q.UpsertAttribute(ctx, database.UpsertAttributeParams{
			Key: a.Key, Level: a.Level, Template: a.Template,
		})
		if err != nil {
			return fmt.Errorf("attribute %s: %w", a.Key, err)
		}
		for _, v := range a.Values {
			id, err := s.q.UpsertAttributeValue(ctx, database.UpsertAttributeValueParams{
				AttributeID: attrID,
				Value:       v.Value,
				Label:       v.Value,
				CustomText:  sql.NullString{String: v.Text, Valid: v.Text != ""},
			})
			if err != nil {
				return fmt.Errorf("value %s/%s: %w", a.Key, v.Value, err)
			}
			s.valueIDs[a.Level+"/"+a.Key+"/"+v.Value] = id
		}
	}
	return nil
}

func (s *seeder) franchise(ctx context.Context, file string) error {
	var f franchiseSeed
	if err := readYAML(file, &f); err != nil {
		return err
	}
	franchiseID, err := s.q.UpsertFranchise(ctx, f.Franchise)
	if err != nil {
		return err
	}

	for _, b := range f.Bands {
		bandID, err := s.q.UpsertBand(ctx, database.UpsertBandParams{
			FranchiseID: franchiseID, Name: b.Name, IsNpc: b.IsNpc,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", b.Name, err)
		}
		if err := s.q.DeleteBandValues(ctx, bandID); err != nil {
			return err
		}
		err = s.each("band", b.Values, func(valueID int32, ambiguous bool) error {
			return s.q.AddBandValue(ctx, database.AddBandValueParams{
				BandID: bandID, ValueID: valueID, IsAmbiguous: ambiguous,
			})
		})
		if err != nil {
			return fmt.Errorf("%s: %w", b.Name, err)
		}

		for _, c := range b.Characters {
			charID, err := s.q.UpsertCharacter(ctx, database.UpsertCharacterParams{
				BandID: bandID, Name: c.Name,
			})
			if err != nil {
				return fmt.Errorf("%s: %w", c.Name, err)
			}
			if err := s.q.DeleteCharacterValues(ctx, charID); err != nil {
				return err
			}
			err = s.each("character", c.Values, func(valueID int32, ambiguous bool) error {
				return s.q.AddCharacterValue(ctx, database.AddCharacterValueParams{
					CharacterID: charID, ValueID: valueID, IsAmbiguous: ambiguous,
				})
			})
			if err != nil {
				return fmt.Errorf("%s: %w", c.Name, err)
			}
		}
	}
	return nil
}

func (s *seeder) each(level string, t traits, add func(valueID int32, ambiguous bool) error) error {
	for key, values := range t {
		for _, raw := range values {
			value, ambiguous := strings.CutSuffix(raw, "?")
			id, ok := s.valueIDs[level+"/"+key+"/"+value]
			if !ok {
				return fmt.Errorf("%s %q is not listed in attributes.yaml (level %s)", key, value, level)
			}
			if err := add(id, ambiguous); err != nil {
				return err
			}
		}
	}
	return nil
}

func readYAML(file string, out any) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return yaml.UnmarshalWithOptions(b, out, yaml.Strict())
}
