// Command mirror makes a docset named for today's date (docsets/YYYY-MM-DD): every page of Tailscale's published docs,
// verbatim. It reads the sitemap, and for each page under the prefix fetches its Markdown twin (the
// same URL with `.md` appended, which Tailscale serves for agents). Nothing is summarized or
// rewritten. Pages without a twin are reported and skipped. One request at a time, with a pause.
//
// This is part of the Tailscale example, not of ttc: ttc only sees docsets, not how they were made.
// The mirror isn't committed (it's Tailscale's content, and it changes); the fetch date goes in
// the docset's .mirrored file, which ttc never shows the participant.
//
//	go run ./products/tailscale-policy/tools/mirror
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

func main() {
	sitemap := flag.String("sitemap", "https://tailscale.com/sitemap.xml", "sitemap URL")
	prefix := flag.String("prefix", "https://tailscale.com/docs/", "mirror only pages under this URL")
	out := flag.String("out", "products/tailscale-policy/docsets/"+time.Now().UTC().Format("2006-01-02"), "docset directory")
	pause := flag.Duration("pause", 500*time.Millisecond, "pause between requests")
	flag.Parse()
	if err := run(*sitemap, *prefix, *out, *pause); err != nil {
		fmt.Fprintln(os.Stderr, "mirror:", err)
		os.Exit(1)
	}
}

var client = &http.Client{Timeout: 30 * time.Second}

func get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ttc-harness-docs-mirror")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func run(sitemap, prefix, out string, pause time.Duration) error {
	body, err := get(sitemap)
	if err != nil {
		return fmt.Errorf("sitemap: %w", err)
	}
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`<loc>(`+regexp.QuoteMeta(prefix)+`[^<]*)</loc>`).FindAllStringSubmatch(string(body), -1) {
		seen[m[1]] = true
	}
	var urls []string
	for u := range seen {
		urls = append(urls, u)
	}
	sort.Strings(urls)
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	fetched, skipped := 0, 0
	for n, u := range urls {
		rel := strings.TrimSuffix(strings.TrimPrefix(u, prefix), "/")
		if rel == "" {
			rel = "index"
		}
		path := filepath.Join(out, rel+".md")
		if _, err := os.Stat(path); err == nil {
			fetched++
			continue
		}
		page, err := get(strings.TrimSuffix(u, "/") + ".md")
		if err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", u, err)
			skipped++
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, page, 0o644); err != nil {
			return err
		}
		fetched++
		if n%100 == 0 {
			fmt.Printf("%d of %d\n", n, len(urls))
		}
		time.Sleep(pause)
	}
	note := fmt.Sprintf("%s (%s*), %d pages, %d skipped, mirrored %s by tools/mirror\n",
		sitemap, prefix, fetched, skipped, time.Now().UTC().Format("2006-01-02"))
	if err := os.WriteFile(filepath.Join(out, ".mirrored"), []byte(note), 0o644); err != nil {
		return err
	}
	fmt.Printf("mirrored %d pages (%d skipped) -> %s\n", fetched, skipped, out)
	return nil
}
