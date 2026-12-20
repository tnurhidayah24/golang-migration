package routes

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tnurhidayah24/golang-migration/app/config"
	middleware "github.com/tnurhidayah24/golang-migration/app/context"
	"github.com/tnurhidayah24/golang-migration/app/rest/handler"
	"github.com/tnurhidayah24/golang-migration/app/rest/request"
)

func TestRequestProtection(t *testing.T) {
	cfg := config.API{RequestLimit: 20, LoginLimit: 1, QueryTimeout: time.Second}
	a := policies{guard: middleware.NewGuard(nil, cfg), timeout: cfg.QueryTimeout}
	router := gin.New()
	probe := func(ctx context.Context, _ *gin.Context, body []byte) (any, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("missing timeout")
		}
		return true, request.Decode(body, &struct{}{})
	}
	e := handler.Endpoint{Handle: probe, Status: 200}
	router.POST("/private", a.Role("editor", e))
	router.POST("/auth", a.Auth(e))
	router.POST("/login", a.Public(handler.Endpoint{Status: 200, Login: true, Handle: probe}))
	router.POST("/refresh", a.Public(e))
	check := func(path, body, media string, status int) {
		t.Helper()
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.Header.Set("Content-Type", media)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s got %d, want %d", path, w.Code, status)
		}
	}
	const json = "application/json"
	check("/auth", "{}", json, 401)
	check("/private", "{}", json, 401)
	check("/login", "{}", "text/plain", 415)
	check("/login", strings.Repeat(" ", 16385), json, 413)
	check("/login?password=test", "{}", json, 400)
	check("/refresh", "{}{}", json, 400)
	check("/refresh", `{"extra":1}`, json, 400)
	check("/login", "{}", json, 200)
	check("/login", "{}", json, 429)
}

func TestRejectEmptyRole(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("empty role accepted")
		}
	}()
	policies{}.Role("", handler.Endpoint{})
}
