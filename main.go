package main

import (
	"./entities"
	"./services"
	"./externalServices"
)


func main () {
	order := entities.Order{
		Id: 1,
		UserFullName: "diyako gz",
		UserEmail: "amirgz98@gmail.com",
		UserPhone: 9123456789,
		Price: float64(100),
		Status: true,
	}

	orderService := services.NewOrderService(externalservices.NewEmailService())

	orderService.CreatOrder(&order)


}