package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// starter is the study from docs/getting-started.md: a made-up product, one task, a docset of its
// docs and an empty one. DATE in a path, and {{DATE}} in product.md, become today's date.
//
//go:embed all:starter
var starter embed.FS

func initStudy(args []string) error {
	c := newFlags("init")
	c.fs.Parse(args)
	if *c.product == "" {
		*c.product = "widgets"
	}
	dir := filepath.Join(*c.root, "products", *c.product)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("%s already exists", dir)
	}
	date := time.Now().UTC().Format("2006-01-02")
	err := fs.WalkDir(starter, "starter", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(path, "starter"), "/")
		target := filepath.Join(dir, strings.ReplaceAll(filepath.FromSlash(rel), "DATE", date))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := starter.ReadFile(path)
		if err != nil {
			return err
		}
		if rel == "product.md" {
			b = []byte(strings.ReplaceAll(string(b), "{{DATE}}", date))
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		return err
	}
	fmt.Printf(`Created %s: a small study of a made-up product's docs.

  ttc show --product %[2]s
  ttc run  --product %[2]s --task all --docset %[3]s,none --reps 3
  ttc summarize results/%[2]s

Then make it yours: edit product.md, the task's checks.yaml and fixtures/, and put your
docs in docsets/. docs/getting-started.md walks through every file.
`, dir, *c.product, date)
	return nil
}
