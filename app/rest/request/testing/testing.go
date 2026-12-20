package testing

import (
	"net/http"

	"github.com/tnurhidayah24/golang-migration/app/rest/request"
	"github.com/tnurhidayah24/golang-migration/app/validation"
)

func List(r *http.Request) (validation.List, error) { return request.List(r) }
