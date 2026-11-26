package extractmethod

import (
	"errors"
	"fmt"
)

type emailSender struct{}

func (emailSender) Send(to, body string) error { return nil }

var mailer emailSender

// ProcessOrderRefactored є висококонцептуальною: вона читається як розповідь (зверху вниз)
// і делегує конкретні кроки спеціалізованим підфункціям одного рівня абстракції.
func ProcessOrderRefactored(order *Order) error {
	if err := validateOrder(order); err != nil {
		return err
	}
	order.TotalAmount = calculateTotal(order.Items)
	if err := notifyCustomer(order); err != nil {
		return fmt.Errorf("notification failed: %w", err)
	}
	return db.Save(order)
}

func validateOrder(order *Order) error {
	if order == nil || len(order.Items) == 0 {
		return errors.New("invalid order: empty order or items")
	}
	return nil
}

func calculateTotal(items []OrderItem) float64 {
	var total float64
	for _, item := range items {
		total += item.Price * float64(item.Quantity)
	}
	if total > 1000.0 {
		total *= 0.9
	}
	return total
}

func notifyCustomer(order *Order) error {
	body := fmt.Sprintf("Шановний клієнте! Ваше замовлення прийнято. Сума: %.2f", order.TotalAmount)
	return mailer.Send(order.CustomerEmail, body)
}
