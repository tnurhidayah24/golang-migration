package response

import (
	"github.com/gin-gonic/gin"
	"github.com/tnurhidayah24/golang-migration/app/validation"
)

type Success struct {
	Success bool `json:"success"`
}

func Page(q validation.List, rows any, total int64) gin.H {
	return gin.H{"data": rows, "current_page": q.Page, "limit": q.Limit, "total_data": total, "total_page": (total + int64(q.Limit) - 1) / int64(q.Limit)}
}
