package app

import (
	"io"
	"testing"

	"github.com/tnurhidayah24/golang-migration/app/database/migration"
	"gorm.io/gorm"
)

func testExampleUpgrade(t *testing.T, db *gorm.DB, versions int, runMigration func(string)) {
	t.Helper()
	execFixture := func(query string) {
		t.Helper()
		if err := db.Exec(query).Error; err != nil {
			t.Fatal(err)
		}
	}
	assertTrue := func(query string) {
		t.Helper()
		var ok bool
		if err := db.Raw(query).Scan(&ok).Error; err != nil || !ok {
			t.Fatalf("%s: %v", query, err)
		}
	}
	// Simulate the previous checksummed history, including any later generated modules.
	execFixture(`DELETE FROM public.golang_migrations WHERE version BETWEEN 20200101000001 AND 20200101000007;
ALTER TABLE public.golang_migrations DROP COLUMN protected;
INSERT INTO public.golang_migrations(version,name,module,checksum,applied_at) VALUES
(1,'baseline','legacy','79a7b973b9fb652dd51db4cbc4298e8a4dcfe471adf10998b79b0ed20826bf96','2023-01-01 UTC'),
(2,'testing_type','legacy','20accabdd0778350127aa6f1b57d1f8bd82cea8602eb90111ae38db1d9ed0fa4','2023-02-01 UTC')`)
	for _, cmd := range []string{"validate", "status", "dry-run"} {
		runMigration(cmd)
	}
	assertTrue("SELECT count(*)=2 FROM public.golang_migrations WHERE version IN (1,2)")
	if err := migration.Run(db, "check", io.Discard); err == nil {
		t.Fatal("production accepted unconverted history")
	}
	runMigration("up")
	runMigration("check")
	assertTrue(`SELECT count(*)=6 FROM public.golang_migrations WHERE protected AND applied_at='2023-01-01 UTC'`)
	assertTrue(`SELECT applied_at='2023-02-01 UTC' AND NOT protected FROM public.golang_migrations WHERE version=20200101000007`)
	for i := versions; i > 6; i-- {
		runMigration("down")
	}
	if err := migration.Run(db, "down", io.Discard); err == nil {
		t.Fatal("rollback of adopted data accepted")
	}
	// Older integer-only history at 001 still needs the final index.
	execFixture(`DELETE FROM public.golang_migrations;
ALTER TABLE public.golang_migrations DROP COLUMN protected, DROP COLUMN checksum, DROP COLUMN module, ALTER COLUMN version TYPE integer;
INSERT INTO public.golang_migrations(version,name) VALUES(1,'baseline')`)
	if err := migration.Run(db, "check", io.Discard); err == nil {
		t.Fatal("pending migration must block production startup")
	}
	runMigration("up")
	assertTrue("SELECT to_regclass('testing.idx_testings_active_type_id') IS NOT NULL AND EXISTS(SELECT 1 FROM testing.v_testing)")
}

func testExampleQueries(t *testing.T, db *gorm.DB, call func(string, map[string]any, string, int) map[string]any, access string) {
	t.Helper()
	const list = "{view_testing{id name}}"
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
}
