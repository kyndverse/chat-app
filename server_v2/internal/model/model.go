package model

type WebResponse[T any] struct {
	Data    T      `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
	Errors  string `json:"errors,omitempty"`
}

type ErrorResponse struct {
	Code    int                 `json:"code"`
	Status  string              `json:"status"`
	Errors  map[string][]string `json:"errors,omitempty"`
	Message string              `json:"message,omitempty"`
}
