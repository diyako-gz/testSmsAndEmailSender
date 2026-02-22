package entities

type Order struct {
	Id           int
	UserFullName string
	UserEmail    string
	UserPhone    int
	Price        float64
	Status       bool
}
