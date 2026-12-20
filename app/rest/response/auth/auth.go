package auth

import service "github.com/tnurhidayah24/golang-migration/app/service/auth"

type User struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func TokenPair(t *service.Tokens, err error) (Tokens, error) {
	if err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, ExpiresIn: t.ExpiresIn}, nil
}
