package domain

// handlers.SendLendRequestHandler
type Peripheral struct {
	SelectionID int    `json:"selection_id"`
	Computer    string `json:"computer"`
	Serial      string `json:"serial"`
	MouseSerial string `json:"mouse_serial"`
}
