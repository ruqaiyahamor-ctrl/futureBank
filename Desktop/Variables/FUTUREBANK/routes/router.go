package routes

import (
	"FTBank/handlers"
	"FTBank/repository"
	"FTBank/service"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"FTBank/middleware"
)


func Router(db *gorm.DB) *mux.Router {
	repo := repository.NewBankRepository(db)
	bankService := service.NewBankService(repo)
	handler := handlers.NewBankHandler(bankService)

	r := mux.NewRouter()

	//define public routes
	r.HandleFunc("/register", handler.RegisterUser).Methods("POST")

	//define protected routes
	protectedRoutes := r.PathPrefix("/api").Subrouter()
	protectedRoutes.Use(middleware.AuthMiddleware)
	
	return r
}