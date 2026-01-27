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
	middleware.VerifyIsGetMethod(w, r)

	rows, err := db.Query(db.ViewLends)
	if middleware.CheckInternalServerStatus(w, err) {
		return
	}
	defer rows.Close()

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
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(lends)
}

// SendLendRequestHandler creates a new lend record for a student borrowing a peripheral device.
func SendLendRequestHandler(w http.ResponseWriter, r *http.Request) {
	middleware.VerifyIsPostMethod(w, r)

	var payload domain.Lend
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// row := db.QueryRow(db.CheckStudentExists, payload.StudentID)
	// count, hadError := middleware.ScanCount(w, row)
	// if hadError {
	// 	return
	// }
	// if count == 0 {
	// 	http.Error(w, "Student does not exist", http.StatusNotFound)
	// 	return
	// }

	// var peripheral domain.Peripheral
	// row := db.QueryRow(db.CheckPeripheralExists, payload.SelectionID)
	// if err := row.Scan(&peripheral.SelectionID, &peripheral.Computer, &peripheral.Serial); err != nil {
	// 	if err == sql.ErrNoRows {
	// 		http.Error(w, "Peripheral does not exist", http.StatusNotFound)
	// 		return
	// 	}
	// 	http.Error(w, err.Error(), http.StatusInternalServerError)
	// 	return
	// }

	// row = db.QueryRow(db.CheckExistingLend, peripheral.Serial, peripheral.MouseSerial)
	// count, hadError = middleware.ScanCount(w, row)
	// if hadError {
	// 	return
	// }
	// if count > 0 {
	// 	http.Error(w, "Peripheral already lent out", http.StatusConflict)
	// 	return
	// }

	var studentId int
	row := db.QueryRow(db.StudentIdFromName, payload.FullName)
	if err := row.Scan(&studentId); err != nil {
		fmt.Printf("%d\n%s\n", studentId, payload.FullName)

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

	_, err := db.Exec(db.InsertLend, studentId, selectionId, payload.ReturnDate)
	if middleware.CheckInternalServerStatus(w, err) {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "lend created"})
}
