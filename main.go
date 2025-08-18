package main

import (
	"encoding/json"
	"fmt"
	"github.com/huuhoang990/wallet/internal/models"
	"github.com/huuhoang990/wallet/internal/repository"
	"github.com/huuhoang990/wallet/internal/services"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <YYYYMM> <csv_file_path>\n", os.Args[0])
		os.Exit(1)
	}

	periodStr := os.Args[1]
	csvFilePath := "file/" + os.Args[2]

	var repo models.TransactionRepository = repository.NewCSVTransactionRepository(csvFilePath)

	walletService := services.NewWalletService(repo)

	history, err := walletService.GetHistory(periodStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating history: %v\n", err)
		os.Exit(1)
	}

	output, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(output))
}
