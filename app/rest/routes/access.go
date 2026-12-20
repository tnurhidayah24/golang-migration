package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	middleware "github.com/tnurhidayah24/golang-migration/app/context"
	"github.com/tnurhidayah24/golang-migration/app/exception"
	"github.com/tnurhidayah24/golang-migration/app/rest/handler"
	"github.com/tnurhidayah24/golang-migration/app/validation"
)

type policies struct {
	guard   *middleware.Guard
	timeout time.Duration
}

func (a policies) Public(e handler.Endpoint) gin.HandlerFunc { return a.wrap(e, true, "") }

func (a policies) Auth(e handler.Endpoint) gin.HandlerFunc { return a.wrap(e, false, "") }

func (a policies) Role(role string, e handler.Endpoint) gin.HandlerFunc {
	if !validation.Role(role) {
		panic("invalid REST role")
	}
	return a.wrap(e, false, role)
}

func (a policies) wrap(e handler.Endpoint, public bool, role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		r := c.Request
		body, err := a.guard.Begin(c.Writer, r, e.AllowQuery, r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch)
		if err != nil {
			fail(c, err)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), a.timeout)
		defer cancel()
		if e.Login {
			release, err := a.guard.LoginSlot(r)
			if err != nil {
				fail(c, err)
				return
			}
			defer release()
		}
		if !public {
			ctx, err = a.guard.Authorize(ctx, r, role)
			if err != nil {
				fail(c, err)
				return
			}
		}
		data, err := e.Handle(ctx, c, body)
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		if err != nil {
			fail(c, err)
			return
		}
		c.JSON(e.Status, data)
	}
}

func fail(c *gin.Context, err error) {
	if err == exception.ErrValidation {
		err = &exception.Error{Code: exception.ErrValidation.Code, Status: 400, Message: "Periksa parameter dan body request."}
	}
	exception.Write(c.Writer, err)
}
