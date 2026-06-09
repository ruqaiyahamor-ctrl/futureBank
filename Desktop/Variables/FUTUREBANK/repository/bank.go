package repository

import (
	"FTBank/models"

	"gorm.io/gorm"
)

type BankRepository interface {
    CheckUserExists(email string) error
    CreateUser(request models.User) error
}


type PostgressBankRepo struct {
	db *gorm.DB
}

// checkUserExists implements [BankRepository].
func (r *PostgressBankRepo) checkUserExists(email string) error {
	panic("unimplemented")
}

// Constructor function for PostgressBankRepository
func NewBankRepository(db *gorm.DB) BankRepository {
	return &PostgressBankRepo{db: db}
}

func (r PostgressBankRepo) CheckUserExists(email string) error {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return err

	}
	return nil

}

func (r PostgressBankRepo) CreateUser(request models.User) error {
	err := r.db.Create(&request).Error
	if err != nil {
		return err
	}
	return nil

}
