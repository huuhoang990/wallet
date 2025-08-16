package services

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func readCsvTransactions(csvFilePath string) ([]Transaction, error) {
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
	expectedHeader := []string{"date", "amount", "content"}
	if len(header) != len(expectedHeader) {
		return nil, fmt.Errorf("invalid header: expected %v, got %v", expectedHeader, header)
	}
	for i, col := range expectedHeader {
		if strings.ToLower(strings.TrimSpace(header[i])) != col {
			return nil, fmt.Errorf("invalid header: expected column %d to be '%s', got '%s'", i, col, header[i])
		}
	}

	var transactions []ParsedTransaction
	for i, record := range records[1:] { // Skip header
		lineNum := i + 2 // +2 because we skipped header and array is 0-indexed

		if len(record) != 3 {
			return nil, fmt.Errorf("line %d: expected 3 columns, got %d", lineNum, len(record))
		}

		// Validate that no columns are empty
		for j, field := range record {
			if strings.TrimSpace(field) == "" {
				return nil, fmt.Errorf("line %d: column %d is empty", lineNum, j+1)
			}
		}

		// Parse date
		date, err := time.Parse("2006/01/02", strings.TrimSpace(record[0]))
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid date format '%s': %w", lineNum, record[0], err)
		}

		// Parse amount
		amount, err := strconv.Atoi(strings.TrimSpace(record[1]))
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid amount '%s': %w", lineNum, record[1], err)
		}

		// Content (already validated as non-empty)
		content := strings.TrimSpace(record[2])

		transactions = append(transactions, ParsedTransaction{
			Date:    date,
			Amount:  amount,
			Content: content,
		})
	}

	return transactions, nil
}
