package handler

import (
	"context"

	"github.com/gin-gonic/gin"
)

type Func func(context.Context, *gin.Context, []byte) (any, error)

// Endpoint keeps parsing and login limits independent of the route's access policy.
type Endpoint struct {
	Handle     Func
	Status     int
	AllowQuery bool
	Login      bool
}
