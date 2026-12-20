package testing

import (
	"context"

	"github.com/gin-gonic/gin"
	input "github.com/tnurhidayah24/golang-migration/app/rest/request/testing"
	"github.com/tnurhidayah24/golang-migration/app/rest/response"
	output "github.com/tnurhidayah24/golang-migration/app/rest/response/testing"
	service "github.com/tnurhidayah24/golang-migration/app/service/testing"
)

type Handler struct{ Service *service.Service }

func (h Handler) List(ctx context.Context, c *gin.Context, _ []byte) (any, error) {
	q, err := input.List(c.Request)
	if err != nil {
		return nil, err
	}
	result, err := h.Service.List(ctx, q, true)
	if err != nil {
		return nil, err
	}
	return response.Page(q, output.Items(result.Data), result.Total), nil
}
