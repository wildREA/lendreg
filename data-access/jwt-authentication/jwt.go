package jwtauth

import (
	models "data-access/domains"
	"net/http"
	"time"

	"github.com/dgrijalva/jwt-go"
)

func setupSecureCookies(w http.ResponseWriter, ts tokenString) {
	http.SetCookie(w, &http.Cookie{
		Name: 		"token",
		Value: 		ts,
		Expires: 	time.Now().Add(time.Hour * 24),
		HttpOnly:	true,
		Secure: 	true,
		SameSite: 	http.SameSiteStrictMode,
	})

	w.Write([]byte("Login successful!"))
}

func createJwtToken(w http.ResponseWriter, r http.Request, p *models.RegisterRequest) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": p.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})
	
	jwtKey := os.Getenv("JWT_KEY")
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		http.Error(w, "Error generating token", http.StatusInternalServerError)
		return
	}

	setupSecureCookies(w, tokenString)
}

func protectedHandler(w http.ResponseWriter, r http.Request, payload) {
	cookie, err := r.Cookie("token")
	if err != nil {
		http.Error(w, "No token provided", http.StatusUnauthorized)
		return
	}

	createJwtToken(w, r, payload)
}
