package extractmethod

import (
	"errors"
	"fmt"
	"net/smtp"
)

type OrderItem struct {
	Price    float64
	Quantity int
}

type Order struct {
	Items         []OrderItem
	TotalAmount   float64
	CustomerEmail string
	Weight        float64
}

type orderStorage struct{}

func (orderStorage) Save(o *Order) error { return nil }

var db orderStorage

// ProcessOrder змішує валідацію, бізнес-розрахунок знижки, формування сповіщення
// та збереження даних (порушення принципу "Одна дія").
func ProcessOrder(order *Order) error {
	if order == nil || len(order.Items) == 0 {
		return errors.New("invalid order")
	}
	// Низькорівневий розрахунок загальної вартості зі знижкою
	var total float64
	for _, item := range order.Items {
		total += item.Price * float64(item.Quantity)
	}
	if total > 1000.0 {
		total *= 0.9 // Знижка 10%
	}
	order.TotalAmount = total
	// Низькорівневе формування тексту листа
	emailBody := "Шановний клієнте! Ваше замовлення прийнято. Сума: " + fmt.Sprintf("%.2f", total)
	if err := smtp.SendMail("smtp.example.com", nil, "shop@example.com", []string{order.CustomerEmail}, []byte(emailBody)); err != nil {
		return err
	}
	return db.Save(order)
}
