package main

import (
	"encoding/json"
	"fmt"
	"github.com/davecgh/go-spew/spew"
	"github.com/huuhoang990/wallet/services"
	"github.com/huuhoang990/wallet/utils"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("not enough arguments")
		os.Exit(1)
	}
	periodStr := os.Args[1]
	csvFilePath := "file/" + os.Args[2]

	targetYear, targetMonth, err := utils.ParsePeriod(periodStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing period: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Parsed period: Year=%d, Month=%d\n", targetYear, targetMonth)

	transactions, err := services.ReadCsvTransactions(csvFilePath)
	if err != nil {
		spew.Dump(transactions)
		fmt.Fprintf(os.Stderr, "Error reading transactions: %v\n", err)
		os.Exit(1)
	}

	filteredTransactions := services.FilterTransactionsByPeriod(transactions, targetYear, targetMonth)

	report := services.GenerateReport(periodStr, filteredTransactions)

	output, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(output))
}
