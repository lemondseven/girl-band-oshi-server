package engine

import (
	"context"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/lemondseven/girl-band-oshi-server/internal/database"
)

const (
	threshold    = 0.85 // * minimal point before to guessing step
	firstLimit   = 20   // * before first guess phase
	extraLimit   = 5    // * after first guess phase, max questions
	minAfterMiss = 3    // * after first guess phase, min questions
	topQuestions = 3    // * pick randomly from the best N questions
)

type fact uint8

const (
	factUnknown fact = iota
	factTrue
	factFalse
	factAmbiguous
)

// * likelihood[fact][answer]: chance of a player giving that answer.
var likelihood = [4]map[string]float64{
	factUnknown:   {"yes": 0.45, "maybe": 0.10, "no": 0.45},
	factTrue:      {"yes": 0.85, "maybe": 0.10, "no": 0.05},
	factFalse:     {"yes": 0.05, "maybe": 0.10, "no": 0.85},
	factAmbiguous: {"yes": 0.25, "maybe": 0.50, "no": 0.25},
}

var answers = []string{"yes", "maybe", "no"}

type Character struct {
	Id   int32
	Name string
}

type Question struct {
	Id   int32 // * attribute_values.id
	Text string
}

type Answer struct {
	QuestionId int32
	Value      string // * yes | maybe | no
}

type State struct {
	Answers    []Answer
	Rejected   []int32 // * characters that were guessed wrong
	SinceGuess int     // * questions answered since the last guess
}

// * Step holds either a Question or a Guess, never both.
type Step struct {
	Question *Question
	Guess    *Character
}

type Engine struct {
	characters []Character
	questions  []Question
	facts      [][]fact      // * facts[character][question]
	index      map[int32]int // * question ID -> position in questions
}

func Load(ctx context.Context, q *database.Queries) (*Engine, error) {
	characters, err := q.ListCharacters(ctx)
	if err != nil {
		return nil, err
	}
	questions, err := q.ListQuestions(ctx)
	if err != nil {
		return nil, err
	}
	facts, err := q.ListCharacterFacts(ctx)
	if err != nil {
		return nil, err
	}
	return build(characters, questions, facts), nil
}

func build(chars []database.ListCharactersRow, questions []database.ListQuestionsRow, rows []database.ListCharacterFactsRow) *Engine {
	type key struct{ character, id int32 }
	filled := map[key]bool{} // * character + attribute
	owned := map[key]fact{}  // * character + value
	for _, r := range rows {
		filled[key{r.CharacterID, r.AttributeID}] = true
		owned[key{r.CharacterID, r.ValueID}] = factTrue
		if r.IsAmbiguous {
			owned[key{r.CharacterID, r.ValueID}] = factAmbiguous
		}
	}

	e := &Engine{index: map[int32]int{}}
	for i, q := range questions {
		text := strings.ReplaceAll(q.Template, "{value}", q.Label)
		if q.CustomText.Valid {
			text = q.CustomText.String
		}
		e.questions = append(e.questions, Question{Id: q.ID, Text: text})
		e.index[q.ID] = i
	}
	for _, c := range chars {
		row := make([]fact, len(questions))
		for i, q := range questions {
			if f, ok := owned[key{c.ID, q.ID}]; ok {
				row[i] = f
			} else if filled[key{c.ID, q.AttributeID}] {
				row[i] = factFalse
			}
		}
		e.characters = append(e.characters, Character{Id: c.ID, Name: c.Name})
		e.facts = append(e.facts, row)
	}
	return e
}

// * Next decides whether to ask another question or make a guess.
// * It returns an empty Step when there is no candidate left.
func (e *Engine) Next(s State) Step {
	probs := e.posterior(s)
	top := -1
	for i, p := range probs {
		if p > 0 && (top < 0 || p > probs[top]) {
			top = i
		}
	}
	if top < 0 {
		return Step{}
	}

	if !shouldGuess(probs[top], s.SinceGuess, len(s.Rejected)) {
		if q := e.pickQuestion(probs, s.Answers); q != nil {
			return Step{Question: q}
		}
	}
	return Step{Guess: &e.characters[top]}
}

func shouldGuess(p float64, sinceGuess, misses int) bool {
	if misses == 0 {
		return p >= threshold || sinceGuess >= firstLimit
	}
	if sinceGuess < minAfterMiss {
		return false
	}
	return p >= threshold || sinceGuess >= extraLimit
}

func (e *Engine) posterior(s State) []float64 {
	probs := make([]float64, len(e.characters))
	for i, c := range e.characters {
		if !slices.Contains(s.Rejected, c.Id) {
			probs[i] = 1
		}
	}
	normalize(probs)

	for _, a := range s.Answers {
		q, ok := e.index[a.QuestionId]
		if !ok {
			continue
		}
		for i := range probs {
			probs[i] *= likelihood[e.facts[i][q]][a.Value]
		}
		normalize(probs)
	}
	return probs
}

// * pickQuestion returns one of the questions with the lowest expected entropy.
func (e *Engine) pickQuestion(probs []float64, asked []Answer) *Question {
	type candidate struct {
		question int
		entropy  float64
	}
	var candidates []candidate
	for q := range e.questions {
		used := slices.ContainsFunc(asked, func(a Answer) bool { return a.QuestionId == e.questions[q].Id })
		if used || !e.useful(q, probs) {
			continue
		}
		candidates = append(candidates, candidate{q, e.expectedEntropy(q, probs)})
	}
	if len(candidates) == 0 {
		return nil
	}

	slices.SortFunc(candidates, func(a, b candidate) int {
		if a.entropy < b.entropy {
			return -1
		}
		if a.entropy > b.entropy {
			return 1
		}
		return 0
	})
	n := min(topQuestions, len(candidates))
	return &e.questions[candidates[rand.IntN(n)].question]
}

// * useful reports whether the remaining candidates have different facts for q.
func (e *Engine) useful(q int, probs []float64) bool {
	first := -1
	for i, p := range probs {
		if p == 0 {
			continue
		}
		if first < 0 {
			first = i
		} else if e.facts[i][q] != e.facts[first][q] {
			return true
		}
	}
	return false
}

func (e *Engine) expectedEntropy(q int, probs []float64) float64 {
	total := 0.0
	for _, answer := range answers {
		sum, h := 0.0, 0.0
		for i, p := range probs {
			if x := p * likelihood[e.facts[i][q]][answer]; x > 0 {
				sum += x
				h -= x * math.Log2(x)
			}
		}
		if sum > 0 {
			total += h + sum*math.Log2(sum)
		}
	}
	return total
}

func normalize(probs []float64) {
	sum := 0.0
	for _, p := range probs {
		sum += p
	}
	if sum == 0 {
		return
	}
	for i := range probs {
		probs[i] /= sum
	}
}
