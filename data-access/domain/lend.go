package domain

// handlers.SendLendsAsJSON
type Lend struct {
	StudentID   int    `json:"student_id"`
	FullName    string `json:"full_name"`
	Computer    string `json:"computer"`
	Serial      string `json:"serial"`
	MouseSerial string `json:"mouse_serial"`
	ReturnDate  string `json:"return_date"`
}

// handlers.SendLendRequestHandler
type CreateLend struct {
	StudentID   int    `json:"student_id"`
	SelectionID int    `json:"selection_id"`
	ReturnDate  string `json:"return_date"`
}
