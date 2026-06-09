package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	FirstName        string  `json:"first_name"`
	LastName         string  `json:"last_name"`
	Email            string  `json:"email"`
	Password         string  `json:"password"`
	Address          string  `json:"address"`
	AccountNumber    string  `json:"account_number"`
	AvailableBalance float64 `json:"available_balance"`
}
type Transaction struct {
	gorm.Model
	AccountNumber          string  `json:"account_number"`
	TransactionDate        string  `json:"transaction_date"`
	TransactionType        string  `json:"transaction_type"`
	RecipientAccountNumber string  `json:"receiver_account"`
	Narration              string  `json:"narration"`
}
