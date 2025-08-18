package services

import (
	"fmt"
	"github.com/huuhoang990/wallet/internal/models"
	"github.com/huuhoang990/wallet/internal/utils"
	"sort"
)

type WalletService struct {
	repo models.TransactionRepository
}

func NewWalletService(repo models.TransactionRepository) *WalletService {
	return &WalletService{repo: repo}
}

func (s *WalletService) GetHistory(periodStr string) (models.History, error) {
	transactions, err := s.repo.GetTransactions()
	if err != nil {
		return models.History{}, err
	}

	targetYear, targetMonth, err := utils.ParsePeriod(periodStr)
	if err != nil {
		return models.History{}, err
	}

	filteredTransactions := filterTransactionsByPeriod(transactions, targetYear, targetMonth)

	return generateHistory(periodStr, filteredTransactions), nil
}

func filterTransactionsByPeriod(transactions []models.Transaction, targetYear, targetMonth int) []models.Transaction {
	var filtered []models.Transaction
	for _, tx := range transactions {
		if tx.Date.Year() == targetYear && int(tx.Date.Month()) == targetMonth {
			filtered = append(filtered, tx)
		}
	}
	return filtered
}

func generateHistory(periodStr string, transactions []models.Transaction) models.History {
	// Sort transactions by date in descending order.
	sort.Slice(transactions, func(i, j int) bool {
		return transactions[i].Date.After(transactions[j].Date)
	})

	var totalIncome, totalExpenditure int
	var outputTransactions []models.OutputTransaction

	for _, tx := range transactions {
		if tx.Amount > 0 {
			totalIncome += tx.Amount
		} else {
			totalExpenditure += tx.Amount
		}

		outputTransactions = append(outputTransactions, models.OutputTransaction{
			Date:    tx.Date.Format("2006-01-02"),
			Amount:  fmt.Sprintf("%d", tx.Amount),
			Content: tx.Content,
		})
	}

	formattedPeriod := fmt.Sprintf("%s/%s", periodStr[:4], periodStr[4:])

	return models.History{
		Period:           formattedPeriod,
		TotalIncome:      totalIncome,
		TotalExpenditure: totalExpenditure,
		Transactions:     outputTransactions,
	}
}
