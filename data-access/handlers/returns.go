// GO THROUG THE LOGIC; I SMELL HIDDEN ERRORS

package handlers

import (
	"data-access/db"
	"data-access/domain"
	"data-access/middleware"
	"encoding/json"
	"fmt"
	"net/http"
)

// GetLendsRequestHandler provides data of lends with return date from the database in JSON format.
func GetReturnsRequestHandler(w http.ResponseWriter, r *http.Request) {
	if middleware.DebugFetch(w, r) {
		return
	}

	if !middleware.VerifyIsGetMethod(w, r) {
		return
	}

	rows, err := db.Query(db.ViewReturns)
	if middleware.CheckInternalServerStatus(w, err) {
		fmt.Printf("db.Query: failed with error: %v\n", err)
		return
	}

	defer rows.Close()

	returns := []domain.Lend{}
	for rows.Next() {
		var p domain.Lend
		if middleware.ValidateLendQueryScan(w, rows, &p) {
			return
		}

		returns = append(returns, p)
	}

	if middleware.VerifyRowsQueried(w, rows) {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(returns)
}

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

	row := db.QueryRow(db.CheckIsReturned, payload.StudentID, payload.SelectionID, payload.ExpireDate)
	returned, hadError := middleware.ScanExistence(w, row)
	if hadError {
		return
	}
	if returned {
		http.Error(w, "Lend already returned", http.StatusConflict)
		return
	}

	oracleDate := payload.ReturnDate.Format("2006-01-02 15:04:05.000")

	_, err := db.Exec(db.UpdateReturnDate, payload.StudentID, payload.SelectionID, payload.ExpireDate, oracleDate)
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

	row := db.QueryRow(db.CheckIsReturned, payload.StudentID, payload.SelectionID, payload.ExpireDate, payload.ReturnDate)
	exists, hadError := middleware.ScanExistence(w, row)
	if hadError {
		return
	}
	if exists {
		http.Error(w, "Lend is missing a return date", http.StatusConflict)
		return
	}

	_, err := db.Exec(db.UpdateReturnDate, payload.StudentID, payload.SelectionID, payload.ExpireDate)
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

	row := db.QueryRow(db.CheckIsReturned, payload.StudentID, payload.SelectionID, payload.ExpireDate, payload.ReturnDate)
	exists, hadError := middleware.ScanExistence(w, row)
	if hadError {
		return
	}
	if !exists {
		http.Error(w, "Return is non-existent", http.StatusConflict)
		return
	}

	_, err := db.Exec(db.DeleteReturnedLendRecord, payload.StudentID, payload.SelectionID, payload.ExpireDate, payload.ReturnDate)
	if middleware.CheckInternalServerStatus(w, err) {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "return deleted"})
}
