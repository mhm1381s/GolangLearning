package fileops

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func GetFloatFromFile(fileName string) (float64, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return 0, fmt.Errorf("read balance file: %w", err)
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
	if err != nil {
		return 0, fmt.Errorf("parse balance file: %w", err)
	}
	return value, nil
}

func WriteFloatToFile(value float64, fileName string) error {
	return os.WriteFile(fileName, []byte(strconv.FormatFloat(value, 'f', -1, 64)), 0644)
}
