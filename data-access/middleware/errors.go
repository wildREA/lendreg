package middleware

import (
	models "data-access/domain"
	"database/sql"
	"log"
	"net/http"
)

// CheckInternalServerStatus returns true and writes a 500 response when a database operation fails unexpectedly.
func CheckInternalServerStatus(w http.ResponseWriter, err error) bool {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return true
	}

	return false
}

// ValidateLendQueryScan ensures lend query results are usable and reports a server error if they are not.
func ValidateLendQueryScan(w http.ResponseWriter, rows *sql.Rows, p *models.Lend) bool {
	if scanErr := rows.Scan(&p.StudentID, &p.FullName, &p.Computer, &p.Serial, &p.MouseSerial, &p.ReturnDate); scanErr != nil {
		http.Error(w, scanErr.Error(), http.StatusInternalServerError)
		return true
	}

	return false
}

// ValidateUserQueryScan validates a user lookup and translates "not found" into an auth error for login flows.
func ValidateUserQueryScan(w http.ResponseWriter, row *sql.Row, u *models.UserAuth) bool {
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Key); err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return true
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return true
	}

	return false
}

// VerifyRowsQueried checks the iterator for query errors after reading rows.
func VerifyRowsQueried(w http.ResponseWriter, rows *sql.Rows) bool {
	if err := rows.Err(); err != nil {
		log.Printf("RowsQueried")
		http.Error(w, "DB error", http.StatusInternalServerError)
		return true
	}

	return false
}

// ScanExistingUsername retrieves an existing username to support "already taken" validation.
func ScanExistingUsername(w http.ResponseWriter, row *sql.Row) (string, bool) {
	var existingUsername string
	if err := row.Scan(&existingUsername); err != nil {
		if err == sql.ErrNoRows {
			return "", false
		}

		log.Printf("ScanExistingUsername DB error: %v", err)
		http.Error(w, "DB error", http.StatusInternalServerError)
		return "", true
	}

	return existingUsername, false
}

// ScanExistingEmail retrieves an existing email to support "already registered" validation.
func ScanExistingEmail(w http.ResponseWriter, row *sql.Row) (string, bool) {
	var existingEmail string
	if err := row.Scan(&existingEmail); err != nil {
		if err == sql.ErrNoRows {
			return "", false
		}

		log.Printf("ScanExistingEmail DB error: %v", err)
		http.Error(w, "DB error", http.StatusInternalServerError)
		return "", true
	}

	return existingEmail, false
}

// ValidateUserAvailability checks if a username is already in use and returns an appropriate client error.
func ValidateUserAvailability(w http.ResponseWriter, row *sql.Row, u *models.RegisterRequest) bool {
	existingUsername, scanErr := ScanExistingUsername(w, row)
	if scanErr {
		return true
	}

	if existingUsername == u.Username {
		http.Error(w, "Username already exists", http.StatusNotAcceptable)
		return true
	}

	return false
}

// ValidateEmailAvailability checks if an email is already in use and returns an appropriate client error.
func ValidateEmailAvailability(w http.ResponseWriter, row *sql.Row, e *models.RegisterRequest) bool {
	existingEmail, scanErr := ScanExistingEmail(w, row)
	if scanErr {
		return true
	}

	if existingEmail == e.Email {
		http.Error(w, "Email already registered", http.StatusNotAcceptable)
		return true
	}

	return false
}
