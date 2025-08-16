package models

type Transaction struct {
	Date    string `json:"date"`
	Amount  string `json:"amount"`
	Content string `json:"content"`
}
