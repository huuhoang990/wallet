package models

import "time"

type Transaction struct {
	Date    time.Time `json:"date"`
	Amount  int       `json:"amount"`
	Content string    `json:"content"`
}

type OutputTransaction struct {
	Date    string `json:"date"`
	Amount  string `json:"amount"`
	Content string `json:"content"`
}

type TransactionRepository interface {
	GetTransactions() ([]Transaction, error)
}
