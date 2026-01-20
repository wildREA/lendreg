package middleware

import (
	models "data-access/domain"
	"database/sql"
	"net/http"
)

func CheckInternalServerStatus(w http.ResponseWriter, err error) bool {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return true
	}
	return false
}

func ValidateLendQueryScan(w http.ResponseWriter, rows *sql.Rows, p *models.Lend) bool {
	if scanErr := rows.Scan(&p.StudentID, &p.FullName, &p.Computer, &p.Serial, &p.MouseSerial, &p.ReturnDate); scanErr != nil {
		http.Error(w, scanErr.Error(), http.StatusInternalServerError)
		return true
	}
	return false
}

func ValidateUserQueryScan(w http.ResponseWriter, row *sql.Row, u *models.UserAuth) bool {
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash); err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return true
		}
		http.Error(w, "DB error", http.StatusInternalServerError)
		return true
	}
	return false
}

func VerifyRowsQueried(w http.ResponseWriter, rows *sql.Rows) bool {
	if err := rows.Err(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return true
	}
	return false
}
