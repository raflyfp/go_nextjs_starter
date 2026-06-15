package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/raflyfp/golang-nextjs-starter/backend/config"
	"github.com/raflyfp/golang-nextjs-starter/backend/models"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	result := config.DB.Create(&user)

	if result.Error != nil {
		http.Error(w, result.Error.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(user)
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	var users []models.User

	config.DB.Find(&users)

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(users)
}
