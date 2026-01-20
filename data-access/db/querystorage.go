package db

import "database/sql"

const ViewLends = `SELECT * FROM OWL_LENDREG.vLended`

const FindUserByUsernameOrEmail = `
	SELECT id, username, email, password
	FROM OWL_LENDREG.Users
	WHERE username = :1 OR email = :1
`

// Allow query calls from handlers
func Query(query string, args ...interface{}) (*sql.Rows, error) {
	return db.Query(query, args...)
}

func QueryRow(query string, args ...interface{}) *sql.Row {
	return db.QueryRow(query, args...)
}
