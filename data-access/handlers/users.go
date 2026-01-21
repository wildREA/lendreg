package handlers

import (
	"data-access/db"
	"data-access/domain"
	"data-access/middleware"
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// EmailHandler is a helper to the RegisterHandler function, providing checks for emails.
// It's exclusive, save for the username checks, for there are two.
func EmailHandler(w http.ResponseWriter, p *domain.RegisterRequest) bool {
	email := strings.TrimSpace(p.Email)
	if !strings.Contains(email, "@") {
		http.Error(w, "Invalid email", http.StatusUnprocessableEntity)
		return true
	}

	p.Email = email
	emailRow := db.QueryRow(db.CheckIfEmailAlreadyRegistered, p.Email)
	if middleware.ValidateEmailAvailability(w, emailRow, p) {
		return true
	}

	return false
}

// LoginHandler handles all logons from the '/api/login' API.
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	// Validates the request method and ensures the payload is well-formed.
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var payload domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Seeks existing users by username or by email, in comparison to the identifier.
	row := db.QueryRow(db.FindUserByUsernameOrEmail, payload.UsernameOrEmail)

	var u domain.UserAuth
	if middleware.ValidateUserQueryScan(w, row, &u) {
		return
	}

	// middleware.ValidateCredentials: Hash request's password from JSON and compare to username's hashed password in database.

	// If password matches, check if user's key matches when hashed.

	// Check if user is an instructor (role: 'instructor').

	// After password and key validation, authorize client JWT cookies. Refresh every active session once to 30 days from current time, expire after days due.

	// Isues an OK response when authentication succeeds.
	w.WriteHeader(http.StatusOK)
}

// RegisterHandler handles all registrations from the '/api/register' API.
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	// Validates the request method and ensures the payload is well-formed.
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var payload domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Verifies email eligibility and normalizes it for registration purposes.
	if EmailHandler(w, &payload) {
		return
	}

	// Checks username availability to prevent duplicates.
	usernameRow := db.QueryRow(db.CheckUsernameAvailability, payload.Username)
	if middleware.ValidateUserAvailability(w, usernameRow, &payload) {
		return
	}

	// Secures sensitive credentials before persistence.
	passwdHash, err := middleware.HashPassword(w, payload.Password)
	if err != nil {
		return
	}

	payload.Password = passwdHash

	keyHash, err := middleware.HashKey(w, payload.Key)
	if err != nil {
		return
	}

	payload.Key = keyHash

	// FOR TOMORROW: `RegisterUserIntoDB` fails, and thus the whole registration comes to naught.
	// Read server log on failed POST request by then.
	// Persists the new user and responds with a confirmation of registration.
	if err := middleware.RegisterUserIntoDB(&payload); err != nil {
		log.Printf("RegisterUserIntoDB error: %v", err)
		http.Error(w, "Failed to register user", http.StatusInternalServerError)
		return
	}

	// Take from auth and go through with JWT cookies to the client of their credentials.
	// If flexible enough without conflict, might be able to use LoginHandler here: Acts as login -> Verifies user exists -> Grants JWT cookies.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "registered"})
}
