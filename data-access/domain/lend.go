package domain

// handlers.GetLends (specifies identifiers)
type Lend struct {
	StudentID   int    `json:"student_id"`
	FullName    string `json:"full_name"`
	Computer    string `json:"computer"`
	Serial      string `json:"serial"`
	MouseSerial string `json:"mouse_serial"`
	ReturnDate  string `json:"return_date"`
}
