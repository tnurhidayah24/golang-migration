package auth

import (
	"context"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tnurhidayah24/golang-migration/app/exception"
	"github.com/tnurhidayah24/golang-migration/app/rest/request"
	input "github.com/tnurhidayah24/golang-migration/app/rest/request/auth"
	"github.com/tnurhidayah24/golang-migration/app/rest/response"
	output "github.com/tnurhidayah24/golang-migration/app/rest/response/auth"
	service "github.com/tnurhidayah24/golang-migration/app/service/auth"
)

type Handler struct{ Sessions *service.Service }

func (h Handler) Login(ctx context.Context, _ *gin.Context, body []byte) (any, error) {
	var in input.Login
	if err := request.Decode(body, &in); err != nil {
		return nil, err
	}
	return output.TokenPair(h.Sessions.Login(ctx, in.Email, in.Password))
}

func (h Handler) Refresh(ctx context.Context, _ *gin.Context, body []byte) (any, error) {
	var in input.Refresh
	if err := request.Decode(body, &in); err != nil {
		return nil, err
	}
	return output.TokenPair(h.Sessions.Refresh(ctx, in.Token))
}

func (h Handler) Me(ctx context.Context, _ *gin.Context, _ []byte) (any, error) {
	user, ok := service.CurrentUser(ctx)
	if !ok {
		return nil, exception.ErrUnauthorized
	}
	return output.User{ID: strconv.FormatUint(user.UserID, 10), Role: user.Role}, nil
}

func (h Handler) Logout(ctx context.Context, _ *gin.Context, body []byte) (any, error) {
	if len(body) > 0 {
		if err := request.Decode(body, &input.Logout{}); err != nil {
			return nil, err
		}
	}
	return response.Success{Success: true}, h.Sessions.Logout(ctx)
}
