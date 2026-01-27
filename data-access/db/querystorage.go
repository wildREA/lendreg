package db

import "database/sql"

const ViewLends = `SELECT * FROM OWL_LENDREG.VLENDED`

// const ViewPeripherals = `SELECT * FROM OWL_LENDREG.VPERIPHERAL ORDER BY COMPUTER`

const SelectionIdFromSerial = `SELECT SELECTION_ID FROM OWL_LENDREG.VPERIPHERAL WHERE SERIAL = :1`

const StudentIdFromName = `SELECT STUDENT_ID FROM OWL_LENDREG.VSTUDENTS WHERE FULL_NAME = :1`

const FindStudentsByName = `
    SELECT STUDENT_ID, FULL_NAME
    FROM OWL_LENDREG.VSTUDENTS
    WHERE UPPER(FULL_NAME) LIKE '%' || UPPER(:1) || '%'
    ORDER BY FULL_NAME
    FETCH FIRST 10 ROWS ONLY
`

const FindUserByUsernameOrEmail = `
	SELECT ID, USERNAME, EMAIL, PASSWORD, KEY
	FROM OWL_LENDREG.USERS
	WHERE USERNAME = :1 OR EMAIL = :2
`

const FindPeripheralsBySerial = `
    SELECT SELECTION_ID, COMPUTER, SERIAL, MOUSE_SERIAL
    FROM OWL_LENDREG.VPERIPHERAL
    WHERE UPPER(SERIAL) LIKE '%' || UPPER(:1) || '%'
    ORDER BY COMPUTER
    FETCH FIRST 10 ROWS ONLY
`

const CheckStudentExists = `
	SELECT COUNT(*)
	FROM OWL_LENDREG.VSTUDENTS
	WHERE STUDENT_ID = :1
`

const CheckExistingLend = `
    SELECT COUNT(*)
    FROM OWL_LENDREG.VLENDED
    WHERE SERIAL = :1 OR MOUSE_SERIAL = :2
`

const CheckPeripheralExists = `
    SELECT SELECTION_ID, COMPUTER, SERIAL, MOUSE_SERIAL
    FROM OWL_LENDREG.VPERIPHERAL
    WHERE SELECTION_ID = :1
`

const CheckUsernameAvailability = `
	SELECT USERNAME
	FROM OWL_LENDREG.USERS
	WHERE USERNAME = :1
`

const CheckIfEmailAlreadyRegistered = `
	SELECT EMAIL
	FROM OWL_LENDREG.USERS
	WHERE EMAIL = :1
`

const InsertLend = `
	INSERT INTO OWL_LENDREG.LEND (STUDENT_ID, SELECTION_ID, LEND_EXPIRE)
	VALUES (:1, :2, TO_DATE(:3, 'DD-MM-YYYY'))
`

const InsertUser = `
	INSERT INTO OWL_LENDREG.USERS (USERNAME, EMAIL, PASSWORD, KEY)
	VALUES (:1, :2, :3, :4)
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
