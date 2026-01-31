package http

type CreateCoinRequest struct {
	Symbol string `json:"symbol"`
	Name   string `json:"name"`
}
