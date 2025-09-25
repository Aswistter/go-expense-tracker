package main

import (
	"github.com/Aswistter/go-expense-tracker/internal/models"
	"github.com/Aswistter/go-expense-tracker/internal/service"
	"github.com/k0kubun/pp/v3"
)

func main() {
	purchase := models.Expense{
		ID:          1,
		Date:        "01.01.2000",
		Description: "покупка",
		Amount:      0,
		Category:    "Порка",
	}

	err := service.SaveAll(purchase)
	if err != nil {
		pp.Println(err)
	}
}
