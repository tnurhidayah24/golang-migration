package generator

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanAndRegistration(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"go.mod", "app/graphql/schema/root-query.go", "app/graphql/schema/root-mutation.go", "app/graphql/schema/root-schema.go", "app/database/migration/migration.go", "app/database/seeder/seeder.go"} {
		b, err := os.ReadFile(filepath.Join("..", "..", name))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"../escape", "invalid-name", "func", "testing", ""} {
		if Generate(root, bad, false, io.Discard) == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if err := Generate(root, "sample_book", true, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "app/service")); !os.IsNotExist(err) {
		t.Fatal("dry-run modified files")
	}
	for _, name := range []string{"sample_book", "sample_author"} {
		if err := Generate(root, name, false, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, "app/graphql/schema/root-mutation.go")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"createSampleBook", "deleteSampleAuthor"} {
		if !strings.Contains(string(before), field) {
			t.Fatal("missing field", field)
		}
	}
	if Generate(root, "sample_book", false, io.Discard) == nil {
		t.Fatal("duplicate accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(before) {
		t.Fatal("duplicate modified registry")
	}
}
