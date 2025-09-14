package main

import (
	"encoding/json"
	"net/http"
	"log"
	"go-rest-api/internal/account"
)

func greet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode("hello world")
}

func main (){
	accountService := account.NewService()
	accountHandler := account.NewHandler(accountService)
	http.HandleFunc("/", greet)
	http.HandleFunc("/account", accountHandler.GetAccounts)
	log.Println("Server running on port 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}