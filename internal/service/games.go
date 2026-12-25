package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lemondseven/girl-band-oshi-server/internal/database"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	gamesdto "github.com/lemondseven/girl-band-oshi-server/internal/dto/games"
	"github.com/lemondseven/girl-band-oshi-server/internal/engine"
	gonanoid "github.com/matoous/go-nanoid/v2"
)

const maxGuesses = 3

type gameService struct {
	db     *sql.DB
	q      *database.Queries
	engine *engine.Engine
}

func (g *gameService) Create(ctx context.Context) (*gamesdto.GameStep, error) {
	gameId, err := gonanoid.New()
	if err != nil {
		return nil, err
	}

	var step *gamesdto.GameStep
	err = g.withTx(ctx, func(q *database.Queries) error {
		if err := q.CreateGame(ctx, gameId); err != nil {
			return err
		}
		step, err = g.advance(ctx, q, gameId)
		return err
	})
	if err != nil {
		return nil, err
	}
	return step, nil
}

func (g *gameService) Get(ctx context.Context, gameId string) (*gamesdto.GameStep, error) {
	row, err := g.q.GetGameStep(ctx, gameId)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrGameNotFound
	}
	if err != nil {
		return nil, err
	}

	switch {
	case row.Status != "playing":
		return &gamesdto.GameStep{GameId: gameId, Type: row.Status}, nil
	case row.QuestionNumber.Valid:
		return &gamesdto.GameStep{
			GameId: gameId, Type: "question",
			Number: int(row.QuestionNumber.Int32), Text: row.QuestionText,
		}, nil
	case row.CharacterID.Valid:
		return &gamesdto.GameStep{
			GameId: gameId, Type: "guess",
			Character: &gamesdto.Character{Id: row.CharacterID.Int32, Name: row.CharacterName.String},
		}, nil
	default:
		return nil, domain.ErrInvalidStep
	}
}

func (g *gameService) Answer(ctx context.Context, gameId string, number int32, answer domain.Answer) (*gamesdto.GameStep, error) {
	var step *gamesdto.GameStep
	err := g.withTx(ctx, func(q *database.Queries) error {
		game, err := q.GetGameForUpdate(ctx, gameId)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrGameNotFound
		}
		if err != nil {
			return err
		}
		if game.Status != "playing" {
			return domain.ErrInvalidStep
		}

		rows, err := q.AnswerQuestion(ctx, database.AnswerQuestionParams{
			GameID:   gameId,
			Position: number,
			Answer:   sql.NullString{String: string(answer), Valid: true},
		})
		if err != nil {
			return err
		}
		if rows == 0 {
			return domain.ErrInvalidStep
		}

		step, err = g.advance(ctx, q, gameId)
		return err
	})
	if err != nil {
		return nil, err
	}
	return step, nil
}

func (g *gameService) Feedback(ctx context.Context, gameId string, correct bool) (*gamesdto.GameStep, error) {
	var step *gamesdto.GameStep
	err := g.withTx(ctx, func(q *database.Queries) error {
		game, err := q.GetGameForUpdate(ctx, gameId)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrGameNotFound
		}
		if err != nil {
			return err
		}
		if game.Status != "playing" {
			return domain.ErrInvalidStep
		}

		guess, err := q.AnswerGuess(ctx, database.AnswerGuessParams{
			GameID:    gameId,
			IsCorrect: sql.NullBool{Bool: correct, Valid: true},
		})
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrInvalidStep
		}
		if err != nil {
			return err
		}

		if correct {
			step = &gamesdto.GameStep{GameId: gameId, Type: "won"}
			return q.WinGame(ctx, database.WinGameParams{
				ID:       gameId,
				ActualID: sql.NullInt32{Int32: guess.CharacterID, Valid: true},
			})
		}
		if guess.Position >= maxGuesses {
			step = &gamesdto.GameStep{GameId: gameId, Type: "lost"}
			return q.SetGameStatus(ctx, database.SetGameStatusParams{ID: gameId, Status: "lost"})
		}

		step, err = g.advance(ctx, q, gameId)
		return err
	})
	if err != nil {
		return nil, err
	}
	return step, nil
}

func (g *gameService) Reveal(ctx context.Context, gameId string, req gamesdto.RevealRequest) (*gamesdto.RevealResult, error) {
	_, err := g.q.GetGameStep(ctx, gameId)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrGameNotFound
	}
	if err != nil {
		return nil, err
	}

	result := &gamesdto.RevealResult{Answers: []gamesdto.RecapAnswer{}}
	params := database.RevealGameParams{ID: gameId}
	if req.CharacterId > 0 {
		character, err := g.q.GetCharacter(ctx, req.CharacterId)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrCharacterNotFound
		}
		if err != nil {
			return nil, err
		}
		result.Character = &gamesdto.Character{Id: character.ID, Name: character.Name}
		params.ActualID = sql.NullInt32{Int32: character.ID, Valid: true}
	} else {
		params.SuggestedName = sql.NullString{String: req.Name, Valid: true}
		params.SuggestedBand = sql.NullString{String: req.Band, Valid: req.Band != ""}
	}

	rows, err := g.q.RevealGame(ctx, params)
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, domain.ErrInvalidStep
	}

	recap, err := g.q.ListRecap(ctx, database.ListRecapParams{GameID: gameId, CharacterID: req.CharacterId})
	if err != nil {
		return nil, err
	}
	for _, r := range recap {
		answer := gamesdto.RecapAnswer{Number: r.Position, Text: r.QuestionText, Answer: r.Answer}
		if r.Expected != "" {
			answer.Expected = &r.Expected
		}
		if r.Answer != "maybe" && (r.Expected == "yes" || r.Expected == "no") {
			result.Total++
			if r.Answer == r.Expected {
				result.Matched++
			}
		}
		result.Answers = append(result.Answers, answer)
	}
	return result, nil
}

func (g *gameService) Characters(ctx context.Context) ([]gamesdto.CharacterOption, error) {
	rows, err := g.q.ListCharacterOptions(ctx)
	if err != nil {
		return nil, err
	}

	characters := []gamesdto.CharacterOption{}
	for _, r := range rows {
		characters = append(characters, gamesdto.CharacterOption{Id: r.ID, Name: r.Name, Band: r.Band})
	}
	return characters, nil
}

func NewGames(db *sql.DB, engine *engine.Engine) domain.GameService {
	return &gameService{
		db:     db,
		q:      database.New(db),
		engine: engine,
	}
}

func (g *gameService) advance(ctx context.Context, q *database.Queries, gameId string) (*gamesdto.GameStep, error) {
	answers, err := q.ListAnswers(ctx, gameId)
	if err != nil {
		return nil, err
	}
	wrong, err := q.ListWrongGuesses(ctx, gameId)
	if err != nil {
		return nil, err
	}

	state := engine.State{SinceGuess: len(answers)}
	for _, a := range answers {
		state.Answers = append(state.Answers, engine.Answer{QuestionId: a.ValueID, Value: a.Answer})
	}
	for _, w := range wrong {
		state.Rejected = append(state.Rejected, w.CharacterID)
		state.SinceGuess = len(answers) - int(w.AfterQuestion)
	}

	next := g.engine.Next(state)
	switch {
	case next.Question != nil:
		number := len(answers) + 1
		err := q.AddQuestion(ctx, database.AddQuestionParams{
			GameID: gameId, Position: int32(number), ValueID: next.Question.Id,
		})
		if err != nil {
			return nil, err
		}
		return &gamesdto.GameStep{GameId: gameId, Type: "question", Number: number, Text: next.Question.Text}, nil

	case next.Guess != nil:
		err := q.AddGuess(ctx, database.AddGuessParams{
			GameID: gameId, Position: int32(len(wrong) + 1),
			AfterQuestion: int32(len(answers)), CharacterID: next.Guess.Id,
		})
		if err != nil {
			return nil, err
		}
		return &gamesdto.GameStep{
			GameId: gameId, Type: "guess",
			Character: &gamesdto.Character{Id: next.Guess.Id, Name: next.Guess.Name},
		}, nil

	default:
		if err := q.SetGameStatus(ctx, database.SetGameStatusParams{ID: gameId, Status: "lost"}); err != nil {
			return nil, err
		}
		return &gamesdto.GameStep{GameId: gameId, Type: "lost"}, nil
	}
}

func (g *gameService) withTx(ctx context.Context, fn func(q *database.Queries) error) error {
	tx, err := g.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := fn(g.q.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit()
}
