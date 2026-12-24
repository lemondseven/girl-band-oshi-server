package dto

type ResponseSuccess[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *T     `json:"data"`
}

type ResponseSuccessPaginated[T any] struct {
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Data    PaginatedData[T] `json:"data"`
}

type PaginatedData[T any] struct {
	Records  *T       `json:"records"`
	Metadata Metadata `json:"metadata"`
}

type Metadata struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"total_pages"`
	TotalItems int `json:"total_items"`
}
