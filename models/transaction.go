package models

import "time"

type Transaction struct {
	Date    time.Time `json:"date"`
	Amount  int       `json:"amount"`
	Content string    `json:"content"`
}
