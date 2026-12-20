// Command packstarter packages the starter from app/generator via go generate.
package main

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/tnurhidayah24/golang-migration/app/generator"
)

func main() {
	root := os.DirFS("../..")
	paths, err := generator.ProjectFiles(root)
	if err != nil {
		log.Fatal(err)
	}
	files, err := exec.Command("git", "-C", "../..", "ls-files", "-z").Output()
	if err != nil {
		log.Fatal(err)
	}
	tracked := map[string]bool{}
	for _, p := range strings.Split(string(files), "\x00") {
		tracked[p] = true
	}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, p := range paths {
		if !tracked[p] {
			log.Fatalf("refusing to bundle untracked file %s", p)
		}
		data, err := fs.ReadFile(root, p)
		if err != nil {
			log.Fatal(err)
		}
		entry, err := w.Create(p)
		if err != nil {
			log.Fatal(err)
		}
		if _, err := entry.Write(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))); err != nil {
			log.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("starter.zip", buf.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}
}
