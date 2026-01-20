package domain

// handlers.LoginHandler
type LoginRequest struct {
	UsernameOrEmail string `json:"usernameOrEmail"`
	Password        string `json:"password"`
	Key             string `json:"key"`
}

type UserAuth struct {
	ID           int64
	Email        string
	Username     string
	PasswordHash string
}
