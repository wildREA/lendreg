package handlers

import (
	"data-access/db"
	"data-access/domain"
	"data-access/middleware"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
)

// GetLendsRequestHandler provides data of lends from the database in JSON format.
func GetLendsRequestHandler(w http.ResponseWriter, r *http.Request) {
	if middleware.DebugFetch(w, r) {
		fmt.Printf("DebugFetch: request intercepted\n")
		return
	}
	fmt.Printf("DebugFetch: passed\n")

	if !middleware.VerifyIsGetMethod(w, r) {
		fmt.Printf("VerifyIsGetMethod: failed\n")
		return
	}
	fmt.Printf("VerifyIsGetMethod: passed\n")

	rows, err := db.Query(db.ViewLends)
	if middleware.CheckInternalServerStatus(w, err) {
		fmt.Printf("db.Query: failed with error: %v\n", err)
		return
	}
	fmt.Printf("db.Query: passed\n")
	defer rows.Close()

	lends := []domain.Lend{}
	for rows.Next() {
		var p domain.Lend
		if middleware.ValidateLendQueryScan(w, rows, &p) {
			fmt.Printf("ValidateLendQueryScan: failed\n")
			return
		}
		fmt.Printf("ValidateLendQueryScan: passed for lend: %+v\n", p)
		lends = append(lends, p)
	}

	if middleware.VerifyRowsQueried(w, rows) {
		fmt.Printf("VerifyRowsQueried: failed\n")
		return
	}
	fmt.Printf("VerifyRowsQueried: passed\n")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(lends)
	fmt.Printf("Response: lends encoded and sent\n")
}

// SendLendRequestHandler creates a new lend record for a student borrowing a peripheral device.
func SendLendRequestHandler(w http.ResponseWriter, r *http.Request) {
	if middleware.DebugFetch(w, r) {
		return
	}

	if !middleware.VerifyIsPostMethod(w, r) {
		return
	}

	var payload domain.Lend
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	row := db.QueryRow(db.CheckExistingLend, payload.Serial)
	count, hadError := middleware.ScanCount(w, row)
	if hadError {
		return
	}
	if count > 0 {
		http.Error(w, "Peripheral already lent out", http.StatusConflict)
		return
	}

	var studentId int
	row = db.QueryRow(db.StudentIdFromName, payload.FullName)
	if err := row.Scan(&studentId); err != nil {

		if err == sql.ErrNoRows {
			http.Error(w, "Student ID with full given name does not exist", http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var selectionId int
	row = db.QueryRow(db.SelectionIdFromSerial, payload.Serial)
	if err := row.Scan(&selectionId); err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Peripheral with given serial does not exist", http.StatusNotFound)
			return
		}

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Printf("studentId: %d, selectionId: %d, serial: %s, count: %d\n", studentId, selectionId, payload.Serial, count)
	// oracleDate := payload.ReturnDate.Format("2006-01-02 15:04:05.000")

	// _, err := db.Exec(db.InsertLend, studentId, selectionId, oracleDate)
	// if middleware.CheckInternalServerStatus(w, err) {
	// 	return
	// }

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "lend created"})
}
