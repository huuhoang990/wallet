package services

import (
	"encoding/csv"
	"fmt"
	"github.com/huuhoang990/wallet/models"
	"os"
	"sort"
	"strconv"
	_ "strconv"
	"strings"
	"time"
	_ "time"
)

func ReadCsvTransactions(csvFilePath string) ([]models.Transaction, error) {
	file, err := os.Open(csvFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("CSV file is empty")
	}

	// Validate header
	header := records[0]
	validHeader := []string{"date", "amount", "content"}
	if len(header) != len(validHeader) {
		return nil, fmt.Errorf("invalid header: expected %v, got %v", validHeader, header)
	}
	for i, col := range validHeader {
		if strings.ToLower(strings.TrimSpace(header[i])) != col {
			return nil, fmt.Errorf("invalid header: expected column %d to be '%s', got '%s'", i, col, header[i])
		}
	}

	var transactions []models.Transaction
	for i, record := range records[1:] {
		lineNum := i + 2

		if len(record) != 3 {
			return nil, fmt.Errorf("line %d: expected 3 columns, got %d", lineNum, len(record))
		}

		for j, field := range record {
			if strings.TrimSpace(field) == "" {
				return nil, fmt.Errorf("line %d: column %d is empty", lineNum, j+1)
			}
		}

		date, err := time.Parse("2006/01/02", strings.TrimSpace(record[0]))
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid date format '%s': %w", lineNum, record[0], err)
		}

		amount, err := strconv.Atoi(strings.TrimSpace(record[1]))
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid amount '%s': %w", lineNum, record[1], err)
		}

		content := strings.TrimSpace(record[2])

		transactions = append(transactions, models.Transaction{
			Date:    date,
			Amount:  amount,
			Content: content,
		})
	}

	return transactions, nil
}

func FilterTransactionsByPeriod(transactions []models.Transaction, targetYear, targetMonth int) []models.Transaction {
	var filtered []models.Transaction
	for _, tx := range transactions {
		if tx.Date.Year() == targetYear && int(tx.Date.Month()) == targetMonth {
			filtered = append(filtered, tx)
		}
	}
	return filtered
}

func GenerateReport(periodStr string, transactions []models.Transaction) models.History {
	// Sort transactions by date in descending order
	sort.Slice(transactions, func(i, j int) bool {
		return transactions[i].Date.After(transactions[j].Date)
	})

	// Calculate totals and build transaction array
	var totalIncome, totalExpenditure int
	var reportTransactions []models.Transaction

	for _, tx := range transactions {
		if tx.Amount > 0 {
			totalIncome += tx.Amount
		} else {
			totalExpenditure += tx.Amount
		}

		reportTransactions = append(reportTransactions, models.Transaction{
			Date:    tx.Date,
			Amount:  tx.Amount,
			Content: tx.Content,
		})
	}

	formattedPeriod := fmt.Sprintf("%s/%s", periodStr[:4], periodStr[4:])

	return models.History{
		Period:           formattedPeriod,
		TotalIncome:      totalIncome,
		TotalExpenditure: totalExpenditure,
		Transactions:     reportTransactions,
	}
}
