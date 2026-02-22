package externalservices

type Notifire interface {
	SendNotify(reciver string, massage string)
}
