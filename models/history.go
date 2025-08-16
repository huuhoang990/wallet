package models

type History struct {
	Period           string
	TotalIncome      int
	TotalExpenditure int
	Transactions     []Transaction
}
