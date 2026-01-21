package handlers

import (
	"data-access/db"
	"data-access/domain"
	"data-access/middleware"
	"encoding/json"
	"net/http"
)

// SendLendsAsJSON provides data of lends from the database in JSON format
func SendLendsAsJSON(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(db.ViewLends)
	if middleware.CheckInternalServerStatus(w, err) {
		return
	}

	defer rows.Close() // Close rows after querying

	lends := []domain.Lend{}
	for rows.Next() {
		var p domain.Lend
		if middleware.ValidateLendQueryScan(w, rows, &p) {
			return
		}
		lends = append(lends, p)
	}

	if middleware.VerifyRowsQueried(w, rows) {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lends)
}
