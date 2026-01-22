package middleware

import (
	"data-access/db"
	"data-access/domain"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// ComparedHashAndPassword verifies the client's hashed password for login matches the hash of the one in the database (if user exists by prior validation)
func CompareHashAndPassword(hash string, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// Hashes password before registration to avoid plain passwords in the Users schema (database)
func HashPassword(w http.ResponseWriter, password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return "", err
	}

	return string(hashed), nil
}

// Hashes key before registration to avoid plain keys in the Users schema (database)
func HashKey(w http.ResponseWriter, key string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(key), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to hash key", http.StatusInternalServerError)
		return "", err
	}

	return string(hashed), nil
}

// RegisterUserIntoDB is used to registrate the provided, if valid, registration body of data into the Users schema (database)
func RegisterUserIntoDB(p *domain.RegisterRequest) error {
	_, err := db.Exec(db.InsertUser, p.Username, p.Email, p.Password, p.Key)
	return err
}

func CheckIfUserIsInstructor() {
	// Later
}
