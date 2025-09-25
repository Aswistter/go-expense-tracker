package models

type Expense struct {
	ID          int
	Date        string
	Description string
	Amount      float64
	Category    string
	//CreatedAt   time.Time
	//UpdatedAt   time.Time
}
