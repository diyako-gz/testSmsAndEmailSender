package services

import (
	"fmt"

	"../entities"
	"../externalServices"
)

type OrderServices struct {
	// EmailService *externalservices.EmailService
	// SmsService   *externalservices.SmsService

	Notifire externalservices.Notifire
}

func (o *OrderServices) CreatOrder(order *entities.Order) *entities.Order {
	fmt.Printf("order created: %v \n", order)

	o.Notifire.SendNotify(order.UserEmail, "order created")

	return order
}

func NewOrderService(notifire externalservices.Notifire) *OrderServices {
	return &OrderServices{
		Notifire: notifire,
	}
}
