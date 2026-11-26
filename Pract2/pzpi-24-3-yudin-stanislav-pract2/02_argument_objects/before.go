package argumentobjects

import "time"

type Transaction struct {
	ID     string
	Amount float64
}

// SearchTransactions приймає забагато однотипних параметрів: легко сплутати послідовність
// при виклику, а сигнатура є громіздкою.
func SearchTransactions(
	userID string,
	startDate time.Time,
	endDate time.Time,
	currency string,
	minAmount float64,
	maxAmount float64,
	page int,
	pageSize int,
) ([]Transaction, error) {
	// ... логіка вибірки з бази даних
	return nil, nil
}
