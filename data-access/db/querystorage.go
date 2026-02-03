package db

import "database/sql"

// LEND_EXPIRE AS RETURN_DATE (UX)
const ViewLends = `SELECT STUDENT_ID, SELECTION_ID, FULL_NAME, COMPUTER, SERIAL, MOUSE_SERIAL, RETURN_DATE FROM OWL_LENDREG.VLENT`

// LEND_EXPIRE, RETURN_DATE (BACKEND)
const ViewReturns = `SELECT STUDENT_ID, SELECTION_ID, FULL_NAME, COMPUTER, SERIAL, MOUSE_SERIAL, LEND_EXPIRE, RETURN_DATE FROM OWL_LENDREG.VRETURNS`

const StudentIdFromName = `SELECT STUDENT_ID FROM OWL_LENDREG.VSTUDENTS WHERE FULL_NAME = :1`

const SelectionIdFromSerial = `SELECT SELECTION_ID FROM OWL_LENDREG.VPERIPHERAL WHERE SERIAL = :1`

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

const CheckIsReturned = `
	SELECT RETURN_DATE
	FROM OWL_LENDREG.LEND
	WHERE STUDENT_ID = :1
	AND SELECTION_ID = :2
	AND LEND_EXPIRE = :3
`

const CheckExistingLend = `
	SELECT 1
	FROM OWL_LENDREG.LEND
	WHERE STUDENT_ID = :1
	AND SELECTION_ID = :2
	AND RETURN_DATE IS NULL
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

const InsertDateOfReturn = `
	INSERT INTO OWL_LENDREG.LEND (RETURN_DATE)
	VALUES (TO_TIMESTAMP(:1, 'YYYY-MM-DD HH24:MI:SS.FF3'))
`

const InsertLend = `
	INSERT INTO OWL_LENDREG.LEND (STUDENT_ID, SELECTION_ID, LEND_EXPIRE)
    VALUES (:1, :2, TO_TIMESTAMP(:3, 'YYYY-MM-DD HH24:MI:SS.FF3'))
`

const InsertUser = `
	INSERT INTO OWL_LENDREG.USERS (USERNAME, EMAIL, PASSWORD, KEY)
	VALUES (:1, :2, :3, :4)
`

const UpdateReturnDate = `
	UPDATE OWL_LENDREG.LEND
	SET RETURN_DATE = TO_TIMESTAMP(CURRENT_TIMESTAMP, 'YYYY-MM-DD HH24:MI:SS.FF3')
	WHERE STUDENT_ID = :1
	AND SELECTION_ID = :2
	AND LEND_EXPIRE = :3
`

// Specific identifiers to ensure the correct one is deleted
const DeleteReturnedLendRecord = `
	DELETE FROM OWL_LENDREG.LEND
	WHERE STUDENT_ID = :1
	AND SELECTION_ID = :2
	AND LEND_EXPIRE = :3
	AND RETURN_DATE = :4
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
