package model

type Chat struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Type        string `json:"type"`
	CreatedBy   int64  `json:"created_by"`
	LastMessage string `json:"last_message"`
}
