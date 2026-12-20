package app

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/tnurhidayah24/golang-migration/app/config"
	"github.com/tnurhidayah24/golang-migration/app/database/migration"
	repo "github.com/tnurhidayah24/golang-migration/app/database/repo/auth"
	auth "github.com/tnurhidayah24/golang-migration/app/service/auth"
	"github.com/tnurhidayah24/golang-migration/app/utils"
	"io"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestPostgresFlow(t *testing.T) {
	if os.Getenv("RUN_ISOLATED_DB_TEST") != "1" {
		t.Skip("use compose.test.yaml")
	}
	cfg := config.Config{
		Database: config.Database{Host: "testdb", Port: "5432", User: "postgres", Password: "disposable", Name: "starter_test", SSLMode: "disable"},
		API:      config.API{Development: true, QueryTimeout: 5 * time.Second, RequestLimit: 120, LoginLimit: 5},
		Auth:     config.Auth{Key: bytes.Repeat([]byte{9}, 32), SessionTTL: time.Hour, AccessTTL: time.Minute},
	}
	a, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer a.pool.Close()
	db, err := utils.ConnectDB(cfg.Database)
	if err != nil {
		t.Fatal(err)
	}
	pool, _ := db.DB()
	defer pool.Close()
	var versions int
	if err := db.Raw("SELECT count(*) FROM public.golang_migrations").Scan(&versions).Error; err != nil {
		t.Fatal(err)
	}
	for i := versions; i > 1; i-- {
		if i == 2 {
			// Reproduce the pre-upgrade integer history with both legacy versions applied.
			var original time.Time
			if err := db.Raw("SELECT applied_at FROM public.golang_migrations WHERE version=2").Scan(&original).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Exec("ALTER TABLE public.golang_migrations DROP COLUMN checksum, DROP COLUMN module, ALTER COLUMN version TYPE integer").Error; err != nil {
				t.Fatal(err)
			}
			for _, cmd := range []string{"validate", "status", "dry-run", "up", "validate"} {
				if err := migration.Run(db, cmd, io.Discard); err != nil {
					t.Fatal(cmd, err)
				}
			}
			var intact bool
			if err := db.Raw("SELECT count(*)=2 FROM public.golang_migrations WHERE version IN (1,2) AND module='legacy' AND length(checksum)=64 AND pg_typeof(version)='bigint'::regtype AND (version=1 OR applied_at=?)", original).Scan(&intact).Error; err != nil || !intact {
				t.Fatalf("legacy history changed: %v", err)
			}
			for j := versions; j > 2; j-- {
				if err := migration.Run(db, "down", io.Discard); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := migration.Run(db, "down", io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	if err := migration.Run(db, "down", io.Discard); err == nil {
		t.Fatal("baseline rollback must be blocked")
	}
	if err := migration.Run(db, "check", io.Discard); err == nil {
		t.Fatal("pending migration must block production startup")
	}
	const email = "local@example.com"
	const password = "temporary-test-password"
	if err := auth.CreateUser(context.Background(), repo.New(db), email, []byte(password)); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"up", "down", "up", "check"} {
		if err := migration.Run(db, cmd, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{"/health", "/ready"} {
		w := httptest.NewRecorder()
		a.server.Handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatal(path, w.Code)
		}
	}
	call := func(query string, vars map[string]any, token string, status int) map[string]any {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
		req := httptest.NewRequest("POST", "/", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		a.server.Handler.ServeHTTP(w, req)
		if w.Code != status || w.Header().Get("X-Request-ID") == "" {
			t.Fatalf("expected %d, got %d", status, w.Code)
		}
		var body struct {
			Data   map[string]any
			Errors []struct{ Extensions map[string]any }
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if status != 200 {
			return body.Errors[0].Extensions
		}
		return body.Data
	}
	const login = "mutation Login($input:LoginInput!){login(input:$input){access_token refresh_token}}"
	vars := map[string]any{"input": map[string]any{"email": email, "password": password}}
	const list = "{view_testing{id name}}"
	wrong := map[string]any{"input": map[string]any{"email": email, "password": "wrong-password-example"}}
	if call(login, wrong, "", 401)["code"] != "INVALID_CREDENTIALS" {
		t.Fatal("invalid login error")
	}
	call(list, nil, "", 401)
	call("{__schema{queryType{name}}}", nil, "", 401)
	tokens := call(login, vars, "", 200)["login"].(map[string]any)
	access := tokens["access_token"].(string)
	if os.Getenv("TEST_GENERATED_MODULE") == "1" {
		const create = `mutation { createCiSample(input: {name:"Example"}) { id name } }`
		call(create, nil, access, 403)
		if err := auth.SetRole(context.Background(), repo.New(db), email, "admin"); err != nil {
			t.Fatal(err)
		}
		item := call(create, nil, access, 200)["createCiSample"].(map[string]any)
		params := map[string]any{"id": item["id"]}
		call(`mutation($id:Int!){updateCiSample(id:$id,input:{name:"Changed"}){id}}`, params, access, 200)
		read := `query($id:Int!){view_ci_sample(id:$id){name}}`
		if call(read, params, access, 200)["view_ci_sample"].(map[string]any)["name"] != "Changed" {
			t.Fatal("generated update failed")
		}
		page := call(`{ci_sample_page(search:"Changed",limit:1){total_data data{id}}}`, nil, access, 200)
		if page["ci_sample_page"].(map[string]any)["total_data"] != float64(1) {
			t.Fatal("generated pagination failed")
		}
		call(`mutation($id:Int!){deleteCiSample(id:$id)}`, params, access, 200)
		call(read, params, access, 404)
	}
	if len(call(list, nil, access, 200)["view_testing"].([]any)) != 1 {
		t.Fatal("legacy list changed")
	}
	if err := db.Exec("INSERT INTO testing.testings(name,testing_type_id) VALUES ('Other',1), ('Zoo',1)").Error; err != nil {
		t.Fatal(err)
	}
	second := call(`{testing_page(page:2,limit:1,sort_by:"name",sort_order:DESC){data{name} pagination{total_data total_page}}}`, nil, access, 200)["testing_page"].(map[string]any)
	if second["data"].([]any)[0].(map[string]any)["name"] != "Testing 1" || second["pagination"].(map[string]any)["total_page"] != float64(3) {
		t.Fatal("sorting or offset failed")
	}
	call("{__schema{queryType{name}}}", nil, access, 200)
	call("{testing_page(limit:101){data{id}}}", nil, access, 400)
	result := call(`{testing_page(page:1,limit:1,search:"TESTING",sort_by:"name",sort_order:DESC,testing_type_id:1){data{id testing_type{id name}} pagination{total_data total_page}}}`, nil, access, 200)["testing_page"].(map[string]any)
	if result["pagination"].(map[string]any)["total_data"] != float64(1) || result["data"].([]any)[0].(map[string]any)["testing_type"].(map[string]any)["name"] != "Testing Hello" {
		t.Fatal("page or type mismatch")
	}
	const refresh = "mutation Refresh($token:String!){refreshToken(refresh_token:$token){access_token refresh_token}}"
	old := map[string]any{"token": tokens["refresh_token"]}
	next := call(refresh, old, "", 200)["refreshToken"].(map[string]any)
	t.Run("cleanup", func(t *testing.T) {
		ctx := context.Background()
		r := repo.New(db)
		svc := auth.New(r, cfg.Auth)
		if err := db.Exec(`
			INSERT INTO auth.sessions(id,user_id,expires_at,revoked_at)
			SELECT fixture.id,u.id,fixture.expires,fixture.revoked
			FROM auth.users u CROSS JOIN (VALUES
				('expired',now()-interval '8 days',NULL),
				('revoked',now()+interval '1 day',now()-interval '8 days'),
				('recent_expiry',now()-interval '1 day',NULL),
				('recent_revoke',now()+interval '1 day',now()-interval '1 day')
			) AS fixture(id,expires,revoked) WHERE u.email = ?`, email).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(`INSERT INTO auth.refresh_tokens(hash,session_id,used)
			VALUES ('fixture1','expired',true),('fixture2','revoked',false)`).Error; err != nil {
			t.Fatal(err)
		}
		blocker := db.Begin()
		defer blocker.Rollback()
		if err := blocker.Exec("SELECT pg_advisory_xact_lock(70702002)").Error; err != nil {
			t.Fatal(err)
		}
		const retention = 7 * 24 * time.Hour
		if n, err := svc.CleanupSessions(ctx, retention, 1); err != nil || n != 0 {
			t.Fatalf("concurrent cleanup: deleted %d, error %v", n, err)
		}
		if err := blocker.Rollback().Error; err != nil {
			t.Fatal(err)
		}
		if n, err := svc.CleanupSessions(ctx, retention, 1); err != nil || n != 2 {
			t.Fatalf("cleanup: deleted %d, error %v", n, err)
		}
		var ok bool
		if err := db.Raw(`SELECT
			(SELECT count(*) FROM auth.sessions WHERE id IN ('recent_expiry','recent_revoke')) = 2
			AND NOT EXISTS (SELECT 1 FROM auth.refresh_tokens WHERE session_id IN ('expired','revoked'))`).Scan(&ok).Error; err != nil || !ok {
			t.Fatalf("retention or cascade failed: %v", err)
		}
	})
	call(list, nil, next["access_token"].(string), 200)
	call(refresh, old, "", 401)
	call(list, nil, next["access_token"].(string), 401)
	access = call(login, vars, "", 200)["login"].(map[string]any)["access_token"].(string)
	call("mutation {logout{success}}", nil, access, 200)
	call(list, nil, access, 401)
	cfg.API.Development = false
	prod, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer prod.pool.Close()
	a = prod
	call("{__schema{queryType{name}}}", nil, "", 400)
}
