package main

import (
	"bytes"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tnurhidayah24/golang-migration/app/generator"
)

func TestGoStarterOutsideCheckout(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("GOPROXY", "off")
	var out bytes.Buffer
	if err := generator.GoStarter([]string{"new", "shop", "--dry-run"}, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("shop"); !os.IsNotExist(err) {
		t.Fatal("dry run wrote a project")
	}
	if err := generator.GoStarter([]string{"new", "shop", "--github", "my-team", "--with-testing"}, &out); err != nil {
		t.Fatal(err)
	}
	mod, err := os.ReadFile("shop/go.mod")
	if err != nil || !strings.HasPrefix(string(mod), "module github.com/my-team/shop\n") {
		t.Fatalf("unexpected go.mod: %v", err)
	}
	for _, path := range []string{"shop/.env", "shop/app/graphql/schema/testing", "shop/.github/workflows/ci.yml"} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	if err := generator.GoStarter([]string{"new", "shop"}, &out); err == nil {
		t.Fatal("overwrote existing project")
	}
	if err := generator.GoStarter([]string{"unknown"}, &out); err == nil {
		t.Fatal("accepted unknown command")
	}
}

func TestInvalidModuleOptions(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "shop")
	for _, options := range [][]string{
		{"--github", "team", "--module", "example.com/shop"},
		{"--github="}, {"--module="}, {"--github", "team/shop"},
		{"--github", "bad--team"}, {"--module", "https://example.com/shop"},
		{"--module", "example.com/../shop"},
	} {
		if err := run(append([]string{"new", "shop", "--dir", dest, "--dry-run"}, options...)); err == nil {
			t.Errorf("accepted invalid options %v", options)
		}
	}
}

func TestStarter(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "toko-online")
	if run([]string{"new"}) == nil {
		t.Fatal("missing name accepted")
	}
	if err := run([]string{"new", "--dry-run", "--dir", dest, "toko-online"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("dry run created project")
	}
	if run([]string{"new", "bad/module/../escape", "--dir", dest}) == nil {
		t.Fatal("unsafe module accepted")
	}
	if run([]string{"new", "toko-online", "--dir", root}) == nil {
		t.Fatal("existing directory accepted")
	}
	read := func(dir, path string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var previous string
	for _, tc := range []struct {
		module  string
		options []string
		sample  bool
	}{
		{"toko-online", nil, false},
		{"github.com/my-team/toko-online", []string{"--github", "my-team"}, true},
		{"gitlab.com/company/shop", []string{"--module", "gitlab.com/company/shop"}, false},
	} {
		module, sample := tc.module, tc.sample
		dest := filepath.Join(t.TempDir(), "toko-online")
		args := append([]string{"new", "toko-online", "--dir", dest}, tc.options...)
		if sample {
			args = append(args, "--with-testing")
		}
		if err := run(args); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(read(dest, "go.mod"), "module "+module+"\n") && !strings.HasPrefix(read(dest, "go.mod"), "module "+module+"\r\n") {
			t.Fatal("module not renamed")
		}
		if !strings.Contains(read(dest, "main.go"), "\""+module+"/app") {
			t.Fatal("imports not updated")
		}
		if _, err := os.Stat(filepath.Join(dest, "app/generator/project.go")); !os.IsNotExist(err) || strings.Contains(read(dest, "main.go"), "generator.NewProject") {
			t.Fatal("starter CLI leaked into generated application")
		}
		env := read(dest, ".env")
		if env == previous {
			t.Fatal("reused secrets")
		}
		previous = env
		secrets := map[string]bool{}
		for _, line := range strings.Split(env, "\n") {
			k, v, _ := strings.Cut(line, "=")
			if k == "JWT_SECRET" || k == "DB_PASSWORD" {
				b, err := hex.DecodeString(strings.TrimSpace(v))
				if err != nil || len(b) != 32 {
					t.Fatalf("invalid %s", k)
				}
				secrets[v] = true
			}
		}
		if len(secrets) != 2 {
			t.Fatal("need distinct secrets")
		}
		for _, p := range []string{"database/models/testing", "database/models/references", "database/migration/modules/testing", "database/migration/modules/reference", "graphql/dataloader", "graphql/schema/testing", "example_test.go"} {
			if _, err := os.Stat(filepath.Join(dest, "app", p)); (err == nil) != sample {
				t.Errorf("sample=%v path=%s: %v", sample, p, err)
			}
		}
		query := read(dest, "app/graphql/schema/root-query.go")
		if strings.Contains(query, "view_testing") != sample || !strings.Contains(query, "middleware.Auth(authSchema.MeSchema())") {
			t.Fatal("incorrect root query")
		}
		if strings.Contains(read(dest, "README.md"), "view_testing") != sample {
			t.Fatal("README does not match generated project")
		}
		if err := generator.Generate(dest, "product", false, os.Stdout); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(read(dest, "app/graphql/schema/product/product.go"), module+"/app/graphql/pagination") {
			t.Fatal("generator did not use renamed imports")
		}
		if !testing.Short() {
			build := exec.Command("go", "build", "./...")
			build.Dir = dest
			build.Env = append(os.Environ(), "GOWORK=off")
			if output, err := build.CombinedOutput(); err != nil {
				t.Fatalf("build %s: %v\n%s", module, err, output)
			}
		}
	}
}
