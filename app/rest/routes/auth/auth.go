package auth

import (
	"github.com/tnurhidayah24/golang-migration/app/rest/handler"
	auth "github.com/tnurhidayah24/golang-migration/app/rest/handler/auth"
	service "github.com/tnurhidayah24/golang-migration/app/service/auth"
)

type Routes struct{ Login, Refresh, Me, Logout handler.Endpoint }

func New(sessions *service.Service) Routes {
	h := auth.Handler{Sessions: sessions}
	return Routes{
		Login:   handler.Endpoint{Status: 200, Handle: h.Login, Login: true},
		Refresh: handler.Endpoint{Status: 200, Handle: h.Refresh},
		Me:      handler.Endpoint{Status: 200, Handle: h.Me},
		Logout:  handler.Endpoint{Status: 200, Handle: h.Logout},
	}
}
