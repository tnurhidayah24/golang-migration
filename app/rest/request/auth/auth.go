package auth

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type Refresh struct {
	Token string `json:"refresh_token"`
}
type Logout struct{}
