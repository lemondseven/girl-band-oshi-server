package gamesdto

type AnswerRequest struct {
	Number int32  `json:"number" binding:"required,min=1"`
	Answer string `json:"answer" binding:"required,oneof=yes no maybe"`
}

type FeedbackRequest struct {
	Correct *bool `json:"correct" binding:"required"`
}

type RevealRequest struct {
	CharacterId int32  `json:"character_id" binding:"min=0"`
	Name        string `json:"name" binding:"max=100"`
	Band        string `json:"band" binding:"max=100"`
}

type CharacterOption struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
	Band string `json:"band"`
}

type RevealResult struct {
	Character *GameCharacter `json:"character"`
	Matched   int            `json:"matched"`
	Total     int            `json:"total"`
	Answers   []RecapAnswer  `json:"answers"`
}

type RecapAnswer struct {
	Number   int32   `json:"number"`
	Text     string  `json:"text"`
	Answer   string  `json:"answer"`
	Expected *string `json:"expected"`
}

type GameStep struct {
	GameId    string         `json:"game_id"`
	Type      string         `json:"type"`
	Number    int            `json:"number,omitempty"`
	Text      string         `json:"text,omitempty"`
	Character *GameCharacter `json:"character,omitempty"`
}

type GameCharacter struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
}
