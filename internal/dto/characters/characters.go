package charactersdto

type Character struct {
	Id        int32           `json:"id"`
	Name      string          `json:"name"`
	ImgUrl    *string         `json:"img_url"`
	Band      CharacterObject `json:"band"`
	Franchise CharacterObject `json:"franchise"`
}

type CharacterObject struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
}
