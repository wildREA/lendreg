package handlers

import (
	"data-access/db"
	"data-access/domain"
	"data-access/middleware"
	"encoding/json"
	"net/http"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var payload domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	row := db.QueryRow(db.FindUserByUsernameOrEmail, payload.UsernameOrEmail)

	var u domain.UserAuth
	if middleware.ValidateUserQueryScan(w, row, &u) {
		return
	}

	// middleware.ValidateCredentials: Hash request's password from JSON and compare to username's hashed password in database

	// If password matches, check if user's key matches when hashed

	// Check if user is an instructor (role: 'instructor')

	// After password and key validation, authorize client JWT cookies. Refresh every active session once to 30 days from current time, expire after days due

	// Verify credentials
	w.WriteHeader(http.StatusOK)
}
