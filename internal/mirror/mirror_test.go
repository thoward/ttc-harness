package mirror

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func site(withSitemap bool) *httptest.Server {
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "User-agent: *\nDisallow: /docs/private\n")
	})
	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		if !withSitemap {
			http.NotFound(w, r)
			return
		}
		for _, p := range []string{"/docs", "/docs/md-page", "/docs/html-page", "/docs/private/secret", "/blog/post"} {
			fmt.Fprintf(w, "<url><loc>%s%s</loc></url>\n", srv.URL, p)
		}
	})
	mux.HandleFunc("/docs/md-page.md", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		fmt.Fprint(w, "# MD page\n\nServed as Markdown.\n")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/docs/", "/docs":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<html><head><title>Home</title></head><body><nav>menu</nav><main><h1>Home</h1>
				<a href="md-page">md</a> <a href="/docs/html-page#x">html</a> <a href="/blog/post">blog</a>
				<a href="/docs/private/secret">secret</a> <a href="logo.png">img</a></main></body></html>`)
		case "/docs/html-page":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<html><head><title>HTML page</title></head><body><nav>menu</nav><main><p>Set <code>span</code> to <b>3</b>.</p></main></body></html>`)
		case "/docs/md-page":
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, `<html><body><main>should not be used</main></body></html>`)
		case "/docs/private/secret", "/blog/post":
			fmt.Fprint(w, "<html><body>must not be fetched</body></html>")
		default:
			// a catch-all that answers HTML for any .md, as single-page sites do
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<!doctype html><html><body>not found page</body></html>")
		}
	})
	srv = httptest.NewServer(mux)
	return srv
}

func TestMirror(t *testing.T) {
	for _, withSitemap := range []bool{true, false} {
		srv := site(withSitemap)
		out := t.TempDir()
		sum, err := Run(Options{URL: srv.URL + "/docs", Out: out})
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]bool{"sitemap": withSitemap, "links": !withSitemap}
		if !want[sum.Source] || sum.Pages != 3 || sum.FromMarkdown != 1 || sum.FromHTML != 2 {
			t.Fatalf("sitemap=%v: %+v", withSitemap, sum)
		}
		md, _ := os.ReadFile(filepath.Join(out, "md-page.md"))
		html, _ := os.ReadFile(filepath.Join(out, "html-page.md"))
		home, _ := os.ReadFile(filepath.Join(out, "index.md"))
		if string(md) != "# MD page\n\nServed as Markdown.\n" || !strings.Contains(string(html), "Set `span` to **3**.") ||
			strings.Contains(string(html), "menu") || !strings.HasPrefix(string(html), "# HTML page") || len(home) == 0 {
			t.Fatalf("sitemap=%v: md=%q html=%q", withSitemap, md, html)
		}
		if _, err := os.Stat(filepath.Join(out, "private", "secret.md")); err == nil {
			t.Fatal("fetched a page robots.txt disallows")
		}
		if _, err := os.Stat(filepath.Join(out, ".mirrored")); err != nil {
			t.Fatal("no .mirrored note")
		}
	}
}

func TestRelPath(t *testing.T) {
	p := "https://x.test/docs/"
	for u, want := range map[string]string{"https://x.test/docs": "index.md", p: "index.md",
		p + "a/b/": "a/b.md", p + "c.html": "c.md", p + "d": "d.md"} {
		if got := relPath(u, p); got != want {
			t.Errorf("%s: %s, want %s", u, got, want)
		}
	}
}
