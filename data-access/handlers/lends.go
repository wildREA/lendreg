package handlers

import (
	"data-access/db"
	"data-access/domain"
	"data-access/middleware"
	"encoding/json"
	"net/http"
)

// Get all lends from vLended (JSON)
func SendLendsAsJSON(w http.ResponseWriter, r *http.Request) {
	// Query rows to select all lends
	rows, err := db.Query(db.ViewLends)
	if middleware.CheckInternalServerStatus(w, err) {
		return
	}

	defer rows.Close() // Close rows after querying

	// Assign lends into rows after query scan
	lends := []domain.Lend{}
	for rows.Next() {
		var p domain.Lend
		if middleware.ValidateLendQueryScan(w, rows, &p) {
			return
		}
		lends = append(lends, p)
	}

	// Check server status before sending data
	if middleware.VerifyRowsQueried(w, rows) {
		return
	}

	// Send data as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lends)
}
