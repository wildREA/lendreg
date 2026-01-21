package db

import "database/sql"

const ViewLends = `SELECT * FROM OWL_LENDREG.vLended`

const FindUserByUsernameOrEmail = `
	SELECT id, username, email, password, key
	FROM OWL_LENDREG.Users
	WHERE username = :1 OR email = :1
`

const CheckUsernameAvailability = `
	SELECT username
	FROM OWL_LENDREG.Users
	WHERE username = :1
`

const CheckIfEmailAlreadyRegistered = `
	SELECT email
	FROM OWL_LENDREG.Users
	WHERE email = :1
`

const InsertUser = `
	INSERT INTO OWL_LENDREG.Users (username, email, password, key)
	VALUES (:1, :2, :3, :4);
`

// Allow query calls from handlers
func Query(query string, args ...interface{}) (*sql.Rows, error) {
	return db.Query(query, args...)
}

func QueryRow(query string, args ...interface{}) *sql.Row {
	return db.QueryRow(query, args...)
}

func Exec(query string, args ...interface{}) (sql.Result, error) {
	return db.Exec(query, args...)
}
