package gamesdto

type AnswerRequest struct {
	Number int32  `json:"number" binding:"required,min=1"`
	Answer string `json:"answer" binding:"required,oneof=yes no maybe"`
}

type FeedbackRequest struct {
	Correct *bool `json:"correct" binding:"required"`
}

type RevealRequest struct {
	CharacterId int32 `json:"character_id" binding:"required"`
}

type GameStep struct {
	GameId    string     `json:"game_id"`
	Type      string     `json:"type"`
	Number    int        `json:"number,omitempty"`
	Text      string     `json:"text,omitempty"`
	Character *Character `json:"character,omitempty"`
}

type Character struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
}
