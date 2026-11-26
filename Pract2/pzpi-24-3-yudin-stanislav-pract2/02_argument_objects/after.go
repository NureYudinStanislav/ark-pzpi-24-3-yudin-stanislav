package argumentobjects

import "time"

type DateRange struct {
	Start time.Time
	End   time.Time
}

type AmountRange struct {
	Min float64
	Max float64
}

type TransactionFilter struct {
	UserID   string
	Dates    DateRange
	Amounts  AmountRange
	Currency string
	Page     int
	PageSize int
}

// SearchTransactionsByFilter приймає єдиний об'єкт параметрів.
func SearchTransactionsByFilter(filter TransactionFilter) ([]Transaction, error) {
	// ... логіка пошуку використовує згруповані поля filter
	return nil, nil
}
