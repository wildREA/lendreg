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
	middleware.ServeUniversalLendsQuery(
		w,
		r,
		db.ViewLends,
		func(p *domain.Lend) []interface{} { return middleware.BuildLendScanArgs(p, false) },
		false,
	)
}

// SendLendRequestHandler creates a new lend record for a student borrowing a peripheral device.
func SendLendRequestHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("SendLendRequestHandler: called\n")
	if middleware.DebugFetch(w, r) {
		fmt.Printf("DebugFetch: intercepted\n")
		return
	}

	if !middleware.VerifyIsPostMethod(w, r) {
		fmt.Printf("VerifyIsPostMethod: not POST\n")
		return
	}

	var payload domain.Lend
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		fmt.Printf("JSON decode error: %v\n", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	fmt.Printf("Payload decoded: %+v\n", payload)

	var studentId int
	row := db.QueryRow(db.StudentIdFromName, payload.FullName)
	if err := row.Scan(&studentId); err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("Student not found: %s\n", payload.FullName)
			http.Error(w, "Student ID with full given name does not exist", http.StatusNotFound)
			return
		}
		fmt.Printf("StudentIdFromName query error: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Printf("Student ID found: %d\n", studentId)

	var selectionId int
	row = db.QueryRow(db.SelectionIdFromSerial, payload.Serial)
	if err := row.Scan(&selectionId); err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("Peripheral not found: %s\n", payload.Serial)
			http.Error(w, "Peripheral with given serial does not exist", http.StatusNotFound)
			return
		}
		fmt.Printf("SelectionIdFromSerial query error: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Printf("Selection ID found: %d\n", selectionId)

	row = db.QueryRow(db.CheckExistingLend, studentId, selectionId)
	exists, hadError := middleware.ScanExistence(w, row)
	if hadError {
		fmt.Printf("ScanExistence error\n")
		return
	}
	if exists {
		fmt.Printf("Peripheral already lent out\n")
		http.Error(w, "Peripheral already lent out", http.StatusConflict)
		return
	}
	fmt.Printf("No existing lend found\n")

	oracleDate := payload.ExpireDate.Format("2006-01-02 15:04:05.000")
	fmt.Printf("Expire date formatted: %s\n", oracleDate)

	_, err := db.Exec(db.InsertLend, studentId, selectionId, oracleDate)
	if middleware.CheckInternalServerStatus(w, err) {
		fmt.Printf("InsertLend error: %v\n", err)
		return
	}
	fmt.Printf("Lend inserted successfully\n")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "lend created"})
	fmt.Printf("Response sent: lend created\n")
}
