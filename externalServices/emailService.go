package externalservices

import (
	"fmt"

	"../entities"
)


type EmailService struct {

}


func (emailservice *EmailService) SendEmail(order *entities.Order) {
	fmt.Printf("email sent: %v \n", order)
}

func (emailservice *EmailService) SendNotify(reciver string, massage string) {
	fmt.Printf("email sent: %s %s \n", reciver, massage)
}


func NewEmailService() *EmailService {
	return &EmailService{}
}

