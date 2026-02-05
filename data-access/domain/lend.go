package domain

import (
	"database/sql"
	"encoding/json"
	"time"
)

type OracleTime struct {
	time.Time
}

func (t *OracleTime) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	parsed, err := time.Parse("2006-01-02 15:04:05.000", s)
	if err != nil {
		return err
	}
	t.Time = parsed
	return nil
}

// handlers.lends
// handlers.returns
type Lend struct {
	StudentID      int          `json:"student_id"`
	SelectionID    int          `json:"selection_id"`
	FullName       string       `json:"student_name"`
	Computer       string       `json:"computer"`
	Serial         string       `json:"computer_serial"`
	MouseSerial    string       `json:"mouse_serial"`
	ExpireDate     OracleTime   `json:"due_date"`
	ReturnDate     *time.Time   `json:"return_date,omitempty"`
	ReturnDateScan sql.NullTime `json:"-"`
}
