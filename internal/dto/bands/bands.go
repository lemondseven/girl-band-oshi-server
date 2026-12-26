package bandsdto

type Band struct {
	Id            int32        `json:"id"`
	Name          string       `json:"name"`
	FranchiseName string       `json:"franchise_name"`
	Members       []BandMember `json:"members,omitzero"`
}

type BandMember struct {
	Id     int32   `json:"id"`
	Name   string  `json:"name"`
	ImgUrl *string `json:"img_url"`
}
