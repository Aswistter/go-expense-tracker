package service

import (
	"encoding/json"
	"os"
)
import "github.com/Aswistter/go-expense-tracker/internal/models"

func SaveAll(ex models.Expense) error {
	file, err := os.Create("./data/expenses.json")
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {

		}
	}(file)

	encoder := json.NewEncoder(file)
	err = encoder.Encode(ex)
	if err != nil {
		return err
	}

	return nil
}

func LoadAll(models.Expense, error) error {

	return nil
}
