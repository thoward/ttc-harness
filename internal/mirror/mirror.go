// Package mirror makes a docset from a documentation website: every page under a URL, saved as
// Markdown. It finds pages from the site's sitemap, or by following links if it has none. For each
// page it uses the site's own Markdown version where there is one (the page's URL with .md
// appended, which many docs sites serve for agents), and otherwise converts the page's HTML. It
// respects robots.txt, fetches one page at a time, and pauses between requests.
package mirror

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"golang.org/x/net/html"
)

const UserAgent = "ttc-docs-mirror (+https://github.com/thoward/ttc-harness)"

type Options struct {
	URL      string        // mirror every page under this URL
	Sitemap  string        // the sitemap to read; default <origin>/sitemap.xml, falling back to crawling
	Out      string        // the docset directory to write
	Pause    time.Duration // between requests
	MaxPages int           // stop after this many pages; 0 means no limit
	Log      io.Writer
}

type Summary struct {
	Pages, FromMarkdown, FromHTML, Skipped int
	Source                                 string // "sitemap" or "links"
}

var client = &http.Client{Timeout: 30 * time.Second}

func get(u string) ([]byte, string, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20))
	return b, resp.Header.Get("Content-Type"), err
}

// Run mirrors the site into opts.Out.
func Run(opts Options) (Summary, error) {
	var sum Summary
	base, err := url.Parse(opts.URL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return sum, fmt.Errorf("%q isn't a URL", opts.URL)
	}
	if !strings.HasSuffix(base.Path, "/") {
		base.Path += "/"
	}
	prefix := base.String()
	logf := func(format string, a ...any) {
		if opts.Log != nil {
			fmt.Fprintf(opts.Log, format+"\n", a...)
		}
	}
	robots := loadRobots(base)
	if !robots.allowed(base.Path) {
		return sum, fmt.Errorf("robots.txt doesn't allow %s", prefix)
	}

	pages, err := fromSitemap(opts.Sitemap, base, prefix)
	if err == nil && len(pages) > 0 {
		sum.Source = "sitemap"
	} else {
		if opts.Sitemap != "" {
			return sum, fmt.Errorf("sitemap: %v", err)
		}
		sum.Source = "links"
		pages = nil
	}
	if err := os.MkdirAll(opts.Out, 0o755); err != nil {
		return sum, err
	}

	// Pages from the sitemap are fetched as listed; otherwise links are followed from the start URL.
	queue := append([]string{}, pages...)
	if sum.Source == "links" {
		queue = []string{prefix}
	}
	seen := map[string]bool{}
	for _, u := range queue {
		seen[u] = true
	}
	for i := 0; i < len(queue); i++ {
		if opts.MaxPages > 0 && sum.Pages >= opts.MaxPages {
			break
		}
		u := queue[i]
		pu, _ := url.Parse(u)
		if !robots.allowed(pu.Path) {
			sum.Skipped++
			continue
		}
		md, fromMD, links, err := fetchPage(u)
		if i > 0 {
			time.Sleep(opts.Pause)
		}
		if err != nil {
			logf("skip %s: %v", u, err)
			sum.Skipped++
			continue
		}
		path := filepath.Join(opts.Out, filepath.FromSlash(relPath(u, prefix)))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return sum, err
		}
		if err := os.WriteFile(path, md, 0o644); err != nil {
			return sum, err
		}
		sum.Pages++
		if fromMD {
			sum.FromMarkdown++
		} else {
			sum.FromHTML++
		}
		if sum.Pages%50 == 0 {
			logf("%d pages", sum.Pages)
		}
		if sum.Source == "links" {
			for _, l := range links {
				if n := normalize(l, pu, prefix); n != "" && !seen[n] {
					seen[n] = true
					queue = append(queue, n)
				}
			}
		}
	}
	note := fmt.Sprintf("Mirrored from %s (pages found by %s) on %s by ttc mirror: %d pages, %d from the site's Markdown, %d converted from HTML, %d skipped.\n",
		prefix, sum.Source, time.Now().UTC().Format("2006-01-02"), sum.Pages, sum.FromMarkdown, sum.FromHTML, sum.Skipped)
	if err := os.WriteFile(filepath.Join(opts.Out, ".mirrored"), []byte(note), 0o644); err != nil {
		return sum, err
	}
	if sum.Pages == 0 {
		return sum, errors.New("no pages mirrored")
	}
	return sum, nil
}

// relPath is where a page is saved: its path under the prefix, as a .md file.
func relPath(u, prefix string) string {
	if u+"/" == prefix { // the root, written without its trailing slash
		return "index.md"
	}
	rel := strings.Trim(strings.TrimPrefix(u, prefix), "/")
	rel = strings.TrimSuffix(strings.TrimSuffix(rel, ".html"), ".md")
	if rel == "" {
		rel = "index"
	}
	return rel + ".md"
}

// fetchPage returns the page as Markdown: the site's own Markdown version if it serves one, else
// the page's HTML converted. links are the page's links, for crawling.
func fetchPage(u string) (md []byte, fromMD bool, links []string, err error) {
	if b, ctype, err := get(strings.TrimSuffix(u, "/") + ".md"); err == nil && !looksLikeHTML(b, ctype) {
		return b, true, markdownLinks(b), nil
	}
	b, ctype, err := get(u)
	if err != nil {
		return nil, false, nil, err
	}
	if !looksLikeHTML(b, ctype) {
		return b, true, markdownLinks(b), nil
	}
	doc, err := html.Parse(bytes.NewReader(b))
	if err != nil {
		return nil, false, nil, err
	}
	links = htmlLinks(doc)
	content := mainContent(doc)
	var buf bytes.Buffer
	if err := html.Render(&buf, content); err != nil {
		return nil, false, nil, err
	}
	out, err := htmltomarkdown.ConvertString(buf.String())
	if err != nil {
		return nil, false, nil, err
	}
	if title := pageTitle(doc); title != "" && !strings.HasPrefix(strings.TrimSpace(out), "# ") {
		out = "# " + title + "\n\n" + out
	}
	return []byte(strings.TrimSpace(out) + "\n"), false, links, nil
}

func looksLikeHTML(b []byte, ctype string) bool {
	if strings.Contains(ctype, "text/html") {
		return true
	}
	head := strings.ToLower(strings.TrimSpace(string(b[:min(len(b), 512)])))
	return strings.HasPrefix(head, "<!doctype html") || strings.HasPrefix(head, "<html")
}

// mainContent is the page's <main>, or its <article>, or its <body>: the docs without the site's
// navigation, where the page marks them.
func mainContent(doc *html.Node) *html.Node {
	for _, tag := range []string{"main", "article", "body"} {
		if n := find(doc, tag); n != nil {
			return n
		}
	}
	return doc
}

func find(n *html.Node, tag string) *html.Node {
	if n.Type == html.ElementNode && n.Data == tag {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := find(c, tag); f != nil {
			return f
		}
	}
	return nil
}

func pageTitle(doc *html.Node) string {
	if t := find(doc, "title"); t != nil && t.FirstChild != nil {
		return strings.TrimSpace(t.FirstChild.Data)
	}
	return ""
}

func htmlLinks(n *html.Node) []string {
	var out []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, a := range n.Attr {
				if a.Key == "href" {
					out = append(out, a.Val)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return out
}

var mdLink = regexp.MustCompile(`\]\(([^)\s]+)`)

func markdownLinks(b []byte) []string {
	var out []string
	for _, m := range mdLink.FindAllSubmatch(b, -1) {
		out = append(out, string(m[1]))
	}
	return out
}

// normalize resolves a link against the page it's on, and returns it if it's a page under prefix.
func normalize(link string, page *url.URL, prefix string) string {
	ref, err := url.Parse(link)
	if err != nil {
		return ""
	}
	u := page.ResolveReference(ref)
	u.Fragment, u.RawQuery = "", ""
	u.Path = strings.TrimSuffix(u.Path, ".md")
	s := u.String()
	if !strings.HasPrefix(s, prefix) && s+"/" != prefix {
		return ""
	}
	ext := strings.ToLower(filepath.Ext(u.Path))
	if ext != "" && ext != ".html" && ext != ".htm" {
		return "" // images, archives and the like
	}
	return s
}

var locRe = regexp.MustCompile(`<loc>\s*([^<\s]+)\s*</loc>`)

// fromSitemap lists the pages under prefix in the sitemap, following one level of sitemap index.
func fromSitemap(sitemap string, base *url.URL, prefix string) ([]string, error) {
	if sitemap == "" {
		sitemap = base.Scheme + "://" + base.Host + "/sitemap.xml"
	}
	b, _, err := get(sitemap)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	add := func(body []byte, nested bool) {
		for _, m := range locRe.FindAllSubmatch(body, -1) {
			loc := html.UnescapeString(string(m[1]))
			if nested && strings.HasSuffix(loc, ".xml") {
				if sub, _, err := get(loc); err == nil {
					for _, mm := range locRe.FindAllSubmatch(sub, -1) {
						if l := html.UnescapeString(string(mm[1])); strings.HasPrefix(l, prefix) {
							seen[l] = true
						}
					}
				}
				continue
			}
			if strings.HasPrefix(loc, prefix) || loc+"/" == prefix {
				seen[loc] = true
			}
		}
	}
	add(b, bytes.Contains(b, []byte("<sitemapindex")))
	var out []string
	for u := range seen {
		out = append(out, u)
	}
	sort.Strings(out)
	return out, nil
}

// robots holds the Disallow rules that apply to every user agent ("User-agent: *").
type robots struct{ disallow, allow []string }

func loadRobots(base *url.URL) robots {
	var r robots
	b, _, err := get(base.Scheme + "://" + base.Host + "/robots.txt")
	if err != nil {
		return r
	}
	applies := false
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		line := strings.TrimSpace(strings.SplitN(sc.Text(), "#", 2)[0])
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			applies = v == "*"
		case "disallow":
			if applies && v != "" {
				r.disallow = append(r.disallow, v)
			}
		case "allow":
			if applies && v != "" {
				r.allow = append(r.allow, v)
			}
		}
	}
	return r
}

// allowed applies the longest matching rule, as most crawlers do.
func (r robots) allowed(path string) bool {
	best, ok := -1, true
	for _, d := range r.disallow {
		if strings.HasPrefix(path, d) && len(d) > best {
			best, ok = len(d), false
		}
	}
	for _, a := range r.allow {
		if strings.HasPrefix(path, a) && len(a) >= best {
			best, ok = len(a), true
		}
	}
	return ok
}
