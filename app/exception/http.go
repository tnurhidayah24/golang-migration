package exception

import (
	"encoding/json"
	"net/http"
)

func Write(w http.ResponseWriter, err error) {
	e := Public(err)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if e.Status == 401 {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	if e.Status == 429 {
		w.Header().Set("Retry-After", "60")
	}
	w.WriteHeader(e.Status)
	json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{
		"message": e.Message, "extensions": map[string]any{"code": e.Code, "status": e.Status},
	}}})
}
