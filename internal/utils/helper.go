package utils

import (
	"fmt"
	"strconv"
)

func ParsePeriod(periodStr string) (int, int, error) {
	if len(periodStr) != 6 {
		return 0, 0, fmt.Errorf("period must be in YYYYMM format, got: %s", periodStr)
	}

	year, err := strconv.Atoi(periodStr[:4])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid year in period: %s", periodStr[:4])
	}

	month, err := strconv.Atoi(periodStr[4:])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid month in period: %s", periodStr[4:])
	}

	if month < 1 || month > 12 {
		return 0, 0, fmt.Errorf("month must be between 01 and 12, got: %02d", month)
	}

	return year, month, nil
}
