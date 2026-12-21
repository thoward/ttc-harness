package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/thoward/ttc-harness/internal/mirror"
)

func mirrorDocs(args []string) error {
	c := newFlags("mirror")
	name := c.fs.String("name", time.Now().UTC().Format("2006-01-02"), "the docset's name")
	sitemap := c.fs.String("sitemap", "", "the sitemap to read (default <site>/sitemap.xml, else follow links)")
	pause := c.fs.Duration("pause", 500*time.Millisecond, "pause between requests")
	maxPages := c.fs.Int("max-pages", 0, "stop after this many pages (0: no limit)")
	// The URL may come before or after the flags.
	var site string
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		site, args = args[0], args[1:]
	}
	c.fs.Parse(args)
	if site == "" {
		site = c.fs.Arg(0)
	}
	if site == "" || *c.product == "" {
		return fmt.Errorf("usage: ttc mirror --product <id> [--name <docset>] <docs-url>")
	}
	dir := filepath.Join(*c.root, "products", *c.product)
	if _, err := os.Stat(filepath.Join(dir, "product.md")); err != nil {
		return fmt.Errorf("no study at %s", dir)
	}
	out := filepath.Join(dir, "docsets", *name)
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("%s already exists: choose another --name, or delete it", out)
	}
	sum, err := mirror.Run(mirror.Options{URL: site, Sitemap: *sitemap, Out: out, Pause: *pause,
		MaxPages: *maxPages, Log: os.Stderr})
	if err != nil {
		return err
	}
	fmt.Printf("mirrored %d pages (%d as the site's Markdown, %d converted from HTML, %d skipped) -> %s\n",
		sum.Pages, sum.FromMarkdown, sum.FromHTML, sum.Skipped, out)
	if p, err := c.load(); err == nil {
		if _, err := p.DocsetDir(*name); err != nil {
			fmt.Printf("\nTo use it, declare it in product.md, under ## Docsets:\n\n### Docset: %s\n\n%s's docs, mirrored on %s.\n",
				*name, site, time.Now().UTC().Format("2006-01-02"))
		}
	}
	return nil
}
