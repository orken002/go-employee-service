package model

type Employee struct {
	ID    uint   `json:"id"`
	FIO   string `json:"fio"`
	Phone string `json:"phone"`
	City  string `json:"city"`
}
