package main

import (
	"data-access/db"
	"data-access/handlers"
	jwtauth "data-access/jwt-authentication"
	"data-access/middleware"
	"log"
	"net/http"
)

// logRequest records incoming API requests by method and path.
func logRequest(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next(w, r)
	}
}

// Establish db connection, define HTTP route, start server on port :8080
func main() {
	db.Connect()

	http.HandleFunc("/api/lends", logRequest(middleware.CORS(handlers.SendLendsAsJSON)))
	http.HandleFunc("/api/login", logRequest(middleware.CORS(handlers.LoginHandler)))
	http.HandleFunc("/api/logout", logRequest(middleware.CORS(handlers.LogoutHandler)))
	http.HandleFunc("/api/register", logRequest(middleware.CORS(handlers.RegisterHandler)))
	http.HandleFunc("/api/session", logRequest(middleware.CORS(handlers.SessionHandler)))
	http.HandleFunc("/api/admin", logRequest(middleware.CORS(jwtauth.ProtectedHandler(handlers.AdminHandler))))

	log.Fatal(http.ListenAndServe(":8080", nil))
}
