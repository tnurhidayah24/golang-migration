package generator

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

//go:generate go run ../../internal/packstarter
//go:embed starter.zip
var starterZip []byte

// NewProject keeps local edits when running from the starter checkout.
func NewProject(args []string, out io.Writer) error {
	if _, err := os.Stat("app/generator/project.go"); os.IsNotExist(err) {
		return bundledProject(args, out)
	}
	return newProject(os.DirFS("."), "..", args, out)
}

// GoStarter runs the standalone CLI without reading the caller's project.
func GoStarter(args []string, out io.Writer) error {
	const usage = "Usage: gostarter new NAME [options]\nRun gostarter new --help for options."
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(out, usage)
		return nil
	}
	if args[0] != "new" {
		return errors.New(usage)
	}
	return bundledProject(args[1:], out)
}

func bundledProject(args []string, out io.Writer) error {
	root, err := zip.NewReader(bytes.NewReader(starterZip), int64(len(starterZip)))
	if err != nil {
		return fmt.Errorf("open embedded starter: %w", err)
	}
	return newProject(root, ".", args, out)
}

func newProject(root fs.FS, parent string, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("new", flag.ContinueOnError)
	flags.SetOutput(out)
	api := flags.String("api", "graphql", "API mode: graphql, rest or hybrid")
	include := flags.Bool("with-testing", false, "include the testing example and reference data")
	dry := flags.Bool("dry-run", false, "validate without writing files")
	dir := flags.String("dir", "", "override the destination directory")
	github := flags.String("github", "", "GitHub account or organization")
	custom := flags.String("module", "", "explicit Go module path")
	const usage = "Usage: gostarter new NAME [--api graphql|rest|hybrid] [--github OWNER | --module PATH] [--with-testing] [--dry-run] [--dir PATH]"
	flags.Usage = func() {
		fmt.Fprintln(out, usage)
		flags.PrintDefaults()
	}
	// Allow flags before or after the project name.
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		args = slices.Concat(args[1:], args[:1])
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 1 {
		return errors.New(usage)
	}
	if *api != "graphql" && *api != "rest" && *api != "hybrid" {
		return errors.New("--api must be graphql, rest or hybrid")
	}
	name := flags.Arg(0)
	if !projectName.MatchString(name) || !filepath.IsLocal(name) {
		return fmt.Errorf("invalid project name %q: use letters, digits, hyphens or underscores", name)
	}
	set := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { set[f.Name] = true })
	module := name
	switch {
	case set["github"] && set["module"]:
		return errors.New("--github and --module cannot be used together")
	case set["github"]:
		if !githubOwner.MatchString(*github) || strings.Contains(*github, "--") {
			return fmt.Errorf("invalid GitHub account or organization %q", *github)
		}
		module = "github.com/" + *github + "/" + name
	case set["module"]:
		module = *custom
	}
	dest := *dir
	if dest == "" {
		dest = filepath.Join(parent, name)
	}
	mod, err := fs.ReadFile(root, "go.mod")
	if err != nil {
		return err
	}
	fields := strings.Fields(string(mod))
	if len(fields) < 2 || fields[0] != "module" {
		return errors.New("run new from the starter repository root")
	}
	old := fields[1]
	if err := createProject(root, old, module, dest, *api, *include, *dry); err != nil {
		return err
	}
	fmt.Fprintf(out, "Project %s -> %s (api=%s, testing=%t, dry-run=%t)\n", module, dest, *api, *include, *dry)
	return nil
}

var projectName = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]*$")
var githubOwner = regexp.MustCompile("^[a-zA-Z0-9]([a-zA-Z0-9-]{0,37}[a-zA-Z0-9])?$")
var modulePath = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]*(/[a-zA-Z0-9][a-zA-Z0-9_.-]*)*$")

func createProject(root fs.FS, old, module, dest, api string, example, dry bool) error {
	if !modulePath.MatchString(module) || strings.Contains(module, "..") || strings.Contains(module, "./") || strings.HasSuffix(module, ".") {
		return fmt.Errorf("invalid Go module path %q", module)
	}
	dest = filepath.Clean(dest)
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		return fmt.Errorf("destination must be a new directory: %s", dest)
	}
	paths, err := ProjectFiles(root)
	if err != nil {
		return err
	}
	output := make(map[string][]byte, len(paths))
	for _, p := range paths {
		if !includeFile(p, api) || (!example && isExample(p)) {
			continue
		}
		data, err := fs.ReadFile(root, p)
		if err != nil {
			return err
		}
		if api == "rest" && (p == "go.mod" || p == "go.sum") {
			lines := strings.Split(string(data), "\n")
			lines = slices.DeleteFunc(lines, func(line string) bool { return strings.HasPrefix(strings.TrimSpace(line), "github.com/graphql-go/") })
			data = []byte(strings.Join(lines, "\n"))
		}
		switch {
		case p == "go.mod":
			data = []byte(strings.Replace(string(data), "module "+old, "module "+module, 1))
		case strings.HasSuffix(p, ".go") || p == "README.md":
			text := strings.ReplaceAll(string(data), old+"/", module+"/")
			text, err = render(text, example, api)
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
	return writeProject(output, dest, dry)
}

// ProjectFiles lists the regular template files shared by local and bundled generation.
func ProjectFiles(root fs.FS) ([]string, error) {
	paths := []string{
		"go.mod", "go.sum", "main.go", "README.md", "Dockerfile", ".air.toml",
		".gitignore", ".dockerignore", ".env.example", "compose.yaml", "compose.dev.yaml",
		"compose.test.yaml", ".github/workflows/ci.yml", ".github/templates/cd.yml.disabled",
	}
	err := fs.WalkDir(root, "app", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if p == "app/generator/project.go" {
			return nil
		}
		switch filepath.Ext(p) {
		case ".go", ".sql", ".tmpl", ".sh", ".md":
			paths = append(paths, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, p := range paths {
		info, err := fs.Lstat(root, p)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("expected regular file: %s", p)
		}
	}
	return paths, nil
}

func writeProject(output map[string][]byte, dest string, dry bool) error {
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
		"app/graphql/dataloader/", "app/graphql/resolver/testing/", "app/graphql/schema/testing/", "app/graphql/type-def/testing/", "app/service/testing/",
		"app/rest/handler/testing/", "app/rest/request/testing/", "app/rest/response/testing/", "app/rest/routes/testing/"} {
		if strings.HasPrefix(p, dir) {
			return true
		}
	}
	return strings.HasPrefix(p, "app/database/migration/modules/reference/20200101000004_") ||
		strings.HasPrefix(p, "app/database/migration/modules/testing/2020010100000")
}

func includeFile(p, api string) bool {
	if api == "graphql" {
		return p != "app/rest_flow_test.go" && !strings.HasPrefix(p, "app/rest/") && !strings.HasPrefix(p, "app/generator/templates/rest_")
	}
	if api == "rest" {
		if strings.HasPrefix(p, "app/graphql/") {
			return false
		}
		switch p {
		case "app/context/access.go", "app/context/middleware.go", "app/context/middleware_test.go", "app/exception/graphql.go",
			"app/generator/templates/input.tmpl", "app/generator/templates/resolver.tmpl", "app/generator/templates/schema.tmpl", "app/generator/templates/types.tmpl":
			return false
		}
	}
	return true
}

func render(text string, example bool, api string) (string, error) {
	lines := strings.Split(text, "\n")
	keep := lines[:0]
	skip, inside := false, false
	skipAPI := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch trimmed {
		case "// starter:graphql", "<!-- api:graphql -->":
			skipAPI = api == "rest"
			continue
		case "<!-- api:hybrid -->":
			skipAPI = api != "hybrid"
			continue
		case "<!-- api:rest -->":
			skipAPI = api == "graphql"
			continue
		case "// starter:api-end", "<!-- api:end -->":
			skipAPI = false
			continue
		}
		if skipAPI {
			continue
		}
		if strings.HasPrefix(trimmed, "// starter:rest-line ") {
			if api == "graphql" {
				continue
			}
			line = strings.TrimPrefix(trimmed, "// starter:rest-line ")
		}
		switch trimmed {
		case "// starter:source", "// starter:begin", "<!-- starter:begin -->", "<!-- starter:source -->":
			if inside {
				return "", errors.New("nested starter markers")
			}
			inside = true
			skip = !example || strings.Contains(trimmed, "starter:source")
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
