package externalservices


import (
	"fmt"

	"../entities"
)


type SmsService struct {

}


func (smsservice *SmsService) SendSms(order *entities.Order) {
	fmt.Printf("sms sent: %v \n", order)
}

func (smsservice *SmsService) SendNotify(reciver string, massage string) {
	fmt.Printf("sms sent: %s %s \n", reciver , massage)
}

func NewSmsService() *SmsService {
	return &SmsService{}
}