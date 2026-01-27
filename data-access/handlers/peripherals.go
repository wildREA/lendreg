package handlers

// SearchPeripheralsRequestHandler handles GET requests to search for peripherals by serial number.
// It expects a query parameter 'q' containing the search term and returns matching peripherals as JSON.
// func SearchPeripheralsRequestHandler(w http.ResponseWriter, r *http.Request) {
// middleware.DebugFetch(w, r)

// 	middleware.VerifyIsGetMethod(w, r)

// 	query := r.URL.Query().Get("q")
// 	if query == "" {
// 		http.Error(w, "Query parameter required", http.StatusBadRequest)
// 		return
// 	}

// 	rows, err := db.Query(db.FindPeripheralsBySerial, query)
// 	if middleware.CheckInternalServerStatus(w, err) {
// 		return
// 	}
// 	defer rows.Close()

// 	peripherals := []domain.Peripheral{}
// 	for rows.Next() {
// 		var p domain.Peripheral
// 		if err := rows.Scan(&p.StudentID, &p.SelectionID, &p.Serial, &p.ReturnDate); err != nil {
// 			http.Error(w, err.Error(), http.StatusInternalServerError)
// 			return
// 		}
// 		peripherals = append(peripherals, p)
// 	}

// 	if middleware.VerifyRowsQueried(w, rows) {
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(peripherals)
// }
