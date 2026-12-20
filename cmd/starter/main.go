// Command starter creates an independent project in a new directory.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	include := flag.Bool("with-testing", false, "include the testing example and reference data")
	dry := flag.Bool("dry-run", false, "validate without writing files")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/starter [--with-testing] [--dry-run] MODULE DESTINATION")
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}
	if err := createProject(".", flag.Arg(0), flag.Arg(1), *include, *dry); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Project %s -> %s (testing=%t, dry-run=%t)\n", flag.Arg(0), flag.Arg(1), *include, *dry)
}

var modulePath = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]*(/[a-zA-Z0-9][a-zA-Z0-9_.-]*)*$")

func createProject(src, module, dest string, example, dry bool) error {
	if !modulePath.MatchString(module) || strings.Contains(module, "..") || strings.Contains(module, "./") || strings.HasSuffix(module, ".") {
		return fmt.Errorf("invalid Go module path %q", module)
	}
	dest = filepath.Clean(dest)
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		return fmt.Errorf("destination must be a new directory: %s", dest)
	}
	root := os.DirFS(src)
	mod, err := fs.ReadFile(root, "go.mod")
	if err != nil {
		return err
	}
	fields := strings.Fields(string(mod))
	if len(fields) < 2 || fields[0] != "module" {
		return errors.New("run starter from the repository root")
	}
	old := fields[1]
	paths := []string{
		"go.mod", "go.sum", "main.go", "README.md", "Dockerfile", ".air.toml",
		".gitignore", ".dockerignore", ".env.example", "compose.yaml", "compose.dev.yaml",
		"compose.test.yaml", ".github/workflows/ci.yml", ".github/templates/cd.yml.disabled",
	}
	err = fs.WalkDir(root, "app", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !example && isExample(p) {
			return nil
		}
		switch filepath.Ext(p) {
		case ".go", ".sql", ".tmpl", ".sh", ".md":
			paths = append(paths, p)
		}
		return nil
	})
	if err != nil {
		return err
	}
	output := make(map[string][]byte, len(paths))
	for _, p := range paths {
		info, err := fs.Lstat(root, p)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("expected regular file: %s", p)
		}
		data, err := fs.ReadFile(root, p)
		if err != nil {
			return err
		}
		switch {
		case p == "go.mod":
			data = []byte(strings.Replace(string(data), "module "+old, "module "+module, 1))
		case strings.HasSuffix(p, ".go") || p == "README.md":
			text := strings.ReplaceAll(string(data), old+"/", module+"/")
			text, err = render(text, example)
			if err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			data = []byte(text)
			if strings.HasSuffix(p, ".go") {
				data, err = format.Source(data)
				if err != nil {
					return fmt.Errorf("%s: %w", p, err)
				}
			}
		}
		output[p] = data
	}
	if dry {
		return nil
	}
	if err := os.Mkdir(dest, 0700); err != nil {
		return err
	}
	for p, data := range output {
		path := filepath.Join(dest, p)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			return err
		}
	}
	lines := strings.Split(string(output[".env.example"]), "\n")
	for i, line := range lines {
		key, _, _ := strings.Cut(line, "=")
		if key == "JWT_SECRET" || key == "DB_PASSWORD" {
			var b [32]byte
			rand.Read(b[:])
			lines[i] = key + "=" + hex.EncodeToString(b[:])
		}
	}
	return os.WriteFile(filepath.Join(dest, ".env"), []byte(strings.Join(lines, "\n")), 0600)
}

func isExample(p string) bool {
	switch p {
	case "app/example_test.go", "app/graphql/schema/root-schema_test.go",
		"app/database/seeder/202310_create_seeder_reference_testing_type.go",
		"app/database/seeder/202310_create_seeder_testing_testings.go":
		return true
	}
	for _, dir := range []string{"app/database/models/references/", "app/database/models/testing/", "app/database/repo/testing/",
		"app/graphql/dataloader/", "app/graphql/resolver/testing/", "app/graphql/schema/testing/", "app/graphql/type-def/testing/", "app/service/testing/"} {
		if strings.HasPrefix(p, dir) {
			return true
		}
	}
	return strings.HasPrefix(p, "app/database/migration/modules/reference/20200101000004_") ||
		strings.HasPrefix(p, "app/database/migration/modules/testing/2020010100000")
}

func render(text string, example bool) (string, error) {
	lines := strings.Split(text, "\n")
	keep := lines[:0]
	skip, inside := false, false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch trimmed {
		case "// starter:begin", "<!-- starter:begin -->", "<!-- starter:source -->":
			if inside {
				return "", errors.New("nested starter markers")
			}
			inside = true
			skip = !example || trimmed == "<!-- starter:source -->"
			continue
		case "// starter:end", "<!-- starter:end -->":
			if !inside {
				return "", errors.New("unexpected starter:end")
			}
			skip, inside = false, false
			continue
		}
		if skip {
			continue
		}
		if strings.HasSuffix(trimmed, "// starter:example") {
			if !example {
				continue
			}
			line = strings.TrimSuffix(strings.TrimRight(line, " \t\r"), "// starter:example")
		}
		keep = append(keep, line)
	}
	if inside {
		return "", errors.New("missing starter:end")
	}
	return strings.Join(keep, "\n"), nil
}
