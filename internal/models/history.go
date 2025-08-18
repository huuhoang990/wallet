package models

type History struct {
	Period           string              `json:"period"`
	TotalIncome      int                 `json:"total_income"`
	TotalExpenditure int                 `json:"total_expenditure"`
	Transactions     []OutputTransaction `json:"transactions"`
}
