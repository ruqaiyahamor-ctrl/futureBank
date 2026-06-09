package service

import (
	"FTBank/models"
    "FTBank/repository"
    "FTBank/utils"
    "fmt"
)
type BankService struct {
	BankRepo repository.BankRepository
}


func NewBankService(repo repository.BankRepository) *BankService {
	return &BankService{BankRepo: repo}


}

//check if user exists
func (s *BankService) CheckUserExists(email string) error {
	err := s.BankRepo.CheckUserExists(email)
	if err == nil{
		return fmt.Errorf("user already exists with email %s", email)
	}
	return nil


}
//hash password
func (s *BankService) RegisterUser(user models.User) error {
    err := s.CheckUserExists(user.Email)
    if err != nil {
        return err
    }

    hashPassword, err := utils.HashPassword(user.Password)
    if err != nil {
        return err
    }

    user.Password = hashPassword
    return s.BankRepo.CreateUser(user)
}







