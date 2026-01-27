package handlers

// SearchStudentsRequestHandler provides data of students from the database in JSON format.
// func SearchStudentsRequestHandler(w http.ResponseWriter, r *http.Request) {
// middleware.DebugFetch(w, r)

// 	middleware.VerifyIsGetMethod(w, r)

// 	query := r.URL.Query().Get("q")
// 	if query == "" {
// 		http.Error(w, "Query parameter required", http.StatusBadRequest)
// 		return
// 	}

// 	rows, err := db.Query(db.FindStudentsByName, query)
// 	if middleware.CheckInternalServerStatus(w, err) {
// 		return
// 	}
// 	defer rows.Close()

// 	students := []domain.Student{}
// 	for rows.Next() {
// 		var p domain.Student
// 		if middleware.ValidateStudentsQueryScan(w, rows, &p) {
// 			return
// 		}
// 		students = append(students, p)
// 	}

// 	if middleware.VerifyRowsQueried(w, rows) {
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(students)
// }
