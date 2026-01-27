package domain

// handlers.SendLendsAsJSON
// handlers.SendLendRequestHandler
type Lend struct {
	StudentID   int    `json:"student_id"`
	SelectionID int    `json:"selection_id"`
	FullName    string `json:"full_name"`
	Computer    string `json:"computer"`
	Serial      string `json:"serial"`
	MouseSerial string `json:"mouse_serial"`
	ReturnDate  string `json:"return_date"`
}

// type CreateLend struct {
// 	StudentID   int    `json:"student_id"`
// 	Name        string `json:"name"`
// 	Serial      int    `json:"serial"`
// 	ReturnDate  string `json:"return_date"`
// }
