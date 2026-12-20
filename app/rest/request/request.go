package request

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/tnurhidayah24/golang-migration/app/exception"
	"github.com/tnurhidayah24/golang-migration/app/validation"
)

func ID(raw string) (int, error) {
	id, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || id <= 0 {
		return 0, exception.ErrValidation
	}
	return int(id), nil
}

func Decode(body []byte, dst any) error {
	d := json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	if d.Decode(dst) != nil || d.Decode(new(any)) != io.EOF || bytes.Equal(bytes.TrimSpace(body), []byte("null")) {
		return exception.ErrJSON
	}
	return nil
}

func List(r *http.Request) (validation.List, error) {
	q := validation.List{Page: 1, Limit: 10, Sort: "id", Order: "ASC"}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return q, exception.ErrValidation
	}
	for key, v := range values {
		if len(v) != 1 {
			return q, exception.ErrValidation
		}
		switch key {
		case "page":
			q.Page, err = strconv.Atoi(v[0])
		case "limit":
			q.Limit, err = strconv.Atoi(v[0])
		case "search":
			q.Search = v[0]
		case "sort_by":
			q.Sort = v[0]
		case "sort_order":
			q.Order = v[0]
		default:
			return q, exception.ErrValidation
		}
		if err != nil {
			return q, exception.ErrValidation
		}
	}
	return q, nil
}
