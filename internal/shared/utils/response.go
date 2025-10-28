package utils

type DataResponse[T any] struct {
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
	Status  uint16 `json:"status"`
}

type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}

type PaginatedResponse[T any] struct {
	Status  string     `json:"status"`
	Message string     `json:"message"`
	Data    []T        `json:"data,omitempty"`
	Meta    Pagination `json:"meta"`
}

type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
