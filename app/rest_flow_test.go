package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	repo "github.com/tnurhidayah24/golang-migration/app/database/repo/auth"
	auth "github.com/tnurhidayah24/golang-migration/app/service/auth"
	"gorm.io/gorm"
)

func testRESTFlow(t *testing.T, a *App, db *gorm.DB, email, password string) {
	t.Helper()
	call := func(method, path, body, token string, status int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		a.server.Handler.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d", method, path, w.Code, status)
		}
		var result map[string]any
		if status < 300 && json.Unmarshal(w.Body.Bytes(), &result) != nil {
			t.Fatal("invalid JSON response")
		}
		return result
	}
	const base = "/api/v1/auth/"
	call("GET", base+"me", "", "", 401)
	creds := fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)
	tokens := call("POST", base+"login", creds, "", 200)
	token := tokens["access_token"].(string)
	if call("GET", base+"me", "", token, 200)["role"] != "user" {
		t.Fatal("wrong role")
	}
	// starter:graphql
	call("POST", "/", `{"query":"{me{id}}"}`, token, 200)
	// starter:api-end
	// starter:begin
	call("GET", "/api/v1/testing", "", token, 200)
	// starter:end
	if os.Getenv("TEST_GENERATED_MODULE") == "1" {
		const path = "/api/v1/ci_samples"
		const body = `{"name":"RestTest"}`
		call("POST", path, body, token, 403)
		role := func(value string) {
			if err := auth.SetRole(context.Background(), repo.New(db), email, value); err != nil {
				t.Fatal(err)
			}
		}
		role("admin")
		item := call("POST", path, body, token, 201)
		url := fmt.Sprintf("%s/%.0f", path, item["id"])
		call("PUT", url, `{"name":"Updated"}`, token, 200)
		if call("GET", url, "", token, 200)["name"] != "Updated" {
			t.Fatal("update failed")
		}
		if call("GET", path+"?search=Updated&limit=1", "", token, 200)["total_data"] != float64(1) {
			t.Fatal("wrong total")
		}
		call("DELETE", url, "", token, 200)
		call("GET", url, "", token, 404)
		role("user")
	}
	old := fmt.Sprintf(`{"refresh_token":%q}`, tokens["refresh_token"])
	next := call("POST", base+"refresh", old, "", 200)["access_token"].(string)
	call("GET", base+"me", "", next, 200)
	call("POST", base+"refresh", old, "", 401)
	call("GET", base+"me", "", next, 401)
	token = call("POST", base+"login", creds, "", 200)["access_token"].(string)
	call("POST", base+"logout", "{}", token, 200)
	call("GET", base+"me", "", token, 401)
}
