// Package generator scaffolds a module from the repository root without opening a database.
package generator

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed templates/*.tmpl
var templates embed.FS

type change struct {
	path          string
	before, after []byte
}

func nextVersion(src []byte) (int, error) {
	f, err := parser.ParseFile(token.NewFileSet(), "migration.go", src, 0)
	if err != nil {
		return 0, err
	}
	for _, decl := range f.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, spec := range g.Specs {
			v := spec.(*ast.ValueSpec)
			if len(v.Names) == 1 && v.Names[0].Name == "steps" && len(v.Values) == 1 {
				if list, ok := v.Values[0].(*ast.CompositeLit); ok {
					return len(list.Elts) + 1, nil
				}
			}
		}
	}
	return 0, errors.New("migration steps not found")
}

func Generate(root, name string, dry bool, out io.Writer) error {
	if len(name) > 40 || !regexp.MustCompile("^[a-z][a-z0-9]*(_[a-z][a-z0-9]*)*$").MatchString(name) || !filepath.IsLocal(name) || token.Lookup(name).IsKeyword() {
		return errors.New("use a lowercase snake_case module name, up to 40 characters")
	}
	if name == "public" || name == "information_schema" || strings.HasPrefix(name, "pg_") {
		return errors.New("reserved PostgreSQL schema name")
	}
	parts := strings.Split(name, "_")
	for i, s := range parts {
		parts[i] = strings.ToUpper(s[:1]) + s[1:]
	}
	title := strings.Join(parts, "")
	switch title {
	case "Auth", "Testing", "TestingType", "Pagination", "TestingPage", "Query", "Mutation", "Tokens", "SortOrder", "LoginInput", "LogoutResult", "Reference", "References":
		return errors.New("reserved module name")
	}
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return err
	}
	fields := strings.Fields(string(mod))
	if len(fields) < 2 || fields[0] != "module" {
		return errors.New("invalid go.mod")
	}
	base := fields[1]
	const migration = "app/database/migration/migration.go"
	source, err := os.ReadFile(filepath.Join(root, migration))
	if err != nil {
		return err
	}
	n, err := nextVersion(source)
	if err != nil {
		return err
	}
	version := fmt.Sprintf("%03d", n)
	prefix := "app/database/migration/table/" + version + "_"
	existing, err := filepath.Glob(filepath.Join(root, prefix+"*.sql"))
	if err != nil || len(existing) > 0 {
		return fmt.Errorf("migration %s is already in use", version)
	}
	render := strings.NewReplacer("{{base}}", base, "{{name}}", name, "{{Title}}", title, "{{version}}", version).Replace
	var changes []change
	add := func(path string, old, data []byte) error {
		if strings.HasSuffix(path, ".go") {
			formatted, err := format.Source(data)
			if err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			data = formatted
		}
		changes = append(changes, change{filepath.Join(root, path), old, data})
		return nil
	}
	files := map[string]string{
		"model":    "database/models/{{name}}/{{name}}.go",
		"repo":     "database/repo/{{name}}/{{name}}.go",
		"service":  "service/{{name}}/{{name}}.go",
		"resolver": "graphql/resolver/{{name}}/{{name}}.go",
		"schema":   "graphql/schema/{{name}}/{{name}}.go",
		"types":    "graphql/type-def/{{name}}/{{name}}.go",
		"input":    "graphql/input/{{name}}/{{name}}.go",
		"seed":     "database/seeder/seed_{{name}}.go",
		"up":       "database/migration/table/{{version}}_{{name}}.up.sql",
		"down":     "database/migration/table/{{version}}_{{name}}.down.sql",
	}
	for key, path := range files {
		path = "app/" + render(path)
		if _, err := os.Lstat(filepath.Join(root, path)); !os.IsNotExist(err) {
			return fmt.Errorf("refusing to overwrite %s", path)
		}
		data, err := templates.ReadFile("templates/" + key + ".tmpl")
		if err != nil {
			return err
		}
		if err := add(path, nil, []byte(render(string(data)))); err != nil {
			return err
		}
	}
	edits := map[string]map[string]string{
		migration:                       {"steps": `{"create_{{name}}",[]string{"table/{{version}}_{{name}}.up.sql"},"table/{{version}}_{{name}}.down.sql"},`},
		"app/database/seeder/seeder.go": {"seed": "if err:=Seed{{Title}}(tx);err!=nil{return err}"},
		"app/graphql/schema/root-schema.go": {
			"imports": `{{name}}Schema "{{base}}/app/graphql/schema/{{name}}"`,
			"modules": "{{Title}} *{{name}}Schema.Fields",
			"wire":    "{{Title}}:{{name}}Schema.New(db),"},
		"app/graphql/schema/root-query.go": {"queries": `"view_{{name}}":middleware.Auth(features.{{Title}}.Get()),
 "{{name}}_page":middleware.Auth(features.{{Title}}.Page()),`},
		"app/graphql/schema/root-mutation.go": {"mutations": `"create{{Title}}":middleware.Role("admin",features.{{Title}}.Create()),
 "update{{Title}}":middleware.Role("admin",features.{{Title}}.Update()),
 "delete{{Title}}":middleware.Role("admin",features.{{Title}}.Delete()),`},
	}
	for path, markers := range edits {
		old, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		text := string(old)
		if path == "app/graphql/schema/root-schema.go" && strings.Contains(text, title+":") {
			return fmt.Errorf("module %s already registered", title)
		}
		for key, insert := range markers {
			marker := "// generate:" + key
			if strings.Count(text, marker) != 1 {
				return fmt.Errorf("expected one %s in %s", marker, path)
			}
			for _, match := range regexp.MustCompile(`"([a-zA-Z0-9_]+)"\s*:`).FindAllStringSubmatch(render(insert), -1) {
				if strings.Contains(text, match[0]) {
					return fmt.Errorf("field %s already exists", match[1])
				}
			}
			text = strings.Replace(text, marker, render(insert)+"\n"+marker, 1)
		}
		if err := add(path, old, []byte(text)); err != nil {
			return err
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].path < changes[j].path })
	for _, c := range changes {
		fmt.Fprintln(out, c.path)
	}
	if dry {
		return nil
	}
	return apply(changes)
}

// Preflight the complete plan before writing. Restore earlier files on failure.
func apply(changes []change) (err error) {
	var done []change
	defer func() {
		if err != nil {
			for i := len(done) - 1; i >= 0; i-- {
				c := done[i]
				if c.before == nil {
					err = errors.Join(err, os.Remove(c.path))
				} else {
					err = errors.Join(err, os.WriteFile(c.path, c.before, 0644))
				}
			}
		}
	}()
	for _, c := range changes {
		flags := os.O_WRONLY | os.O_TRUNC
		if c.before == nil {
			if err := os.MkdirAll(filepath.Dir(c.path), 0755); err != nil {
				return err
			}
			flags |= os.O_CREATE | os.O_EXCL
		} else if data, e := os.ReadFile(c.path); e != nil || !bytes.Equal(data, c.before) {
			return fmt.Errorf("file changed: %s", c.path)
		}
		f, e := os.OpenFile(c.path, flags, 0644)
		if e != nil {
			return e
		}
		done = append(done, c)
		_, writeErr := f.Write(c.after)
		if err := errors.Join(writeErr, f.Close()); err != nil {
			return err
		}
	}
	return nil
}
