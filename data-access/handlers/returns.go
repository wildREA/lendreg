// GO THROUG THE LOGIC; I SMELL HIDDEN ERRORS

package handlers

import (
	"data-access/db"
	"data-access/domain"
	"data-access/middleware"
	"encoding/json"
	"net/http"
	"time"
)

func SendReturnHandler(w http.ResponseWriter, r *http.Request) {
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

	var (
		studentId   int
		selectionId int
		expireDate  time.Time
	)
	row := db.QueryRow(db.CheckIsReturned, studentId, selectionId, expireDate)
	returned, hadError := middleware.ScanExistence(w, row)
	if hadError {
		return
	}
	if returned {
		http.Error(w, "Lend already returned", http.StatusConflict)
		return
	}

	oracleDate := payload.ReturnDate.Format("2006-01-02 15:04:05.000")

	_, err := db.Exec(db.UpdateReturnDate, studentId, selectionId, expireDate, oracleDate)
	if middleware.CheckInternalServerStatus(w, err) {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "lend returned"})
}

func RevertReturnHandler(w http.ResponseWriter, r *http.Request) {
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

	var (
		studentId   int
		selectionId int
		expireDate  time.Time
		returnDate  time.Time
	)
	row := db.QueryRow(db.CheckIsReturned, studentId, selectionId, expireDate, returnDate)
	exists, hadError := middleware.ScanExistence(w, row)
	if hadError {
		return
	}
	if exists {
		http.Error(w, "Lend is missing a return date", http.StatusConflict)
		return
	}

	_, err := db.Exec(db.UpdateReturnDate, studentId, selectionId, expireDate)
	if middleware.CheckInternalServerStatus(w, err) {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "return reverted"})
}

func DeleteReturnHandler(w http.ResponseWriter, r *http.Request) {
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

	var (
		studentId   int
		selectionId int
		expireDate  time.Time
		returnDate  time.Time
	)
	row := db.QueryRow(db.CheckIsReturned, studentId, selectionId, expireDate, returnDate)
	exists, hadError := middleware.ScanExistence(w, row)
	if hadError {
		return
	}
	if !exists {
		http.Error(w, "Return is non-existent", http.StatusConflict)
		return
	}

	_, err := db.Exec(db.DeleteReturnedLendRecord, studentId, selectionId, expireDate, returnDate)
	if middleware.CheckInternalServerStatus(w, err) {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "return deleted"})
}
