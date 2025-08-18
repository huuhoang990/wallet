package repository

import (
	"encoding/csv"
	"fmt"
	"github.com/huuhoang990/wallet/internal/models"
	"os"
	"strconv"
	"strings"
	"time"
)

type CSVTransactionRepository struct {
	filePath string
}

func NewCSVTransactionRepository(filePath string) *CSVTransactionRepository {
	return &CSVTransactionRepository{filePath: filePath}
}

func (r *CSVTransactionRepository) GetTransactions() ([]models.Transaction, error) {
	file, err := os.Open(r.filePath)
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
