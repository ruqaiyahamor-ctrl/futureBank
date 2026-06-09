package handlers

import (
	"FTBank/models"
	"FTBank/service"
	"encoding/json"
	"net/http"
)


type BankHandler struct {
	BankService *service.BankService
}

func NewBankHandler(service *service.BankService) *BankHandler {
	return &BankHandler{BankService: service}
}

func (h *BankHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
var user models.User 
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	//call the srvice layer to register the user
	err = h.BankService.RegisterUser(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusCreated)

json.NewEncoder(w).Encode(map[string]string{
    "message": "User registered successfully",
})
}
