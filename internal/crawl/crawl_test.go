package crawl

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// newFakeSite serves a small site and records how often each path is requested.
// Crawl is single-threaded, so the map needs no lock.
func newFakeSite(t *testing.T, external string) (*httptest.Server, map[string]int) {
	t.Helper()

	pages := map[string]string{
		"/": `<a href="a.html">a</a> <a href="x/b.html">b</a> <a href="logo.png">logo</a>` +
			`<a href="private/p.html">p</a> <a href="missing.html">gone</a>` +
			`<a href="` + external + `/other.html">other host</a>`,
		"/a.html":         `<a href="/">home</a> <a href="x/b.html">b</a>`,
		"/x/b.html":       `<a href="../a.html#top">a</a> <a href="c.html">c</a>`,
		"/x/c.html":       `<a href="/index.html">home</a> <a href="d.html">d</a>`,
		"/x/d.html":       `the end`,
		"/private/p.html": `secret`,
	}
	requests := map[string]int{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests[r.URL.Path]++

		if r.URL.Path == "/robots.txt" {
			fmt.Fprint(w, "User-agent: *\nDisallow: /private/\n")
			return
		}

		body, ok := pages[r.URL.Path]
		w.Header().Set("Content-Type", "text/html")
		if !ok {
			w.WriteHeader(http.StatusNotFound)
		}
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)

	return server, requests
}

// paths returns the sorted paths of the crawled pages.
func paths(base string, pages []RawPage) []string {
	var got []string
	for _, p := range pages {
		got = append(got, strings.TrimPrefix(p.URL, base))
	}
	slices.Sort(got)
	return got
}

func TestCrawl(t *testing.T) {
	external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("crawler left the start host and requested %q", r.URL.Path)
	}))
	defer external.Close()

	server, requests := newFakeSite(t, external.URL)

	pages, err := Crawl(context.Background(), server.URL+"/", 100, time.Millisecond)
	if err != nil {
		t.Fatalf("Crawl: %v", err)
	}

	// The 404 page is not returned, and it does not stop the crawl.
	want := []string{"/", "/a.html", "/x/b.html", "/x/c.html", "/x/d.html"}
	if got := paths(server.URL, pages); !slices.Equal(got, want) {
		t.Errorf("crawled %q, want %q", got, want)
	}

	for path, n := range requests {
		if n != 1 {
			t.Errorf("%q requested %d times, want 1", path, n)
		}
	}
	for _, path := range []string{"/private/p.html", "/logo.png"} {
		if requests[path] != 0 {
			t.Errorf("%q was requested, want it skipped", path)
		}
	}
}

func TestCrawlMaxPages(t *testing.T) {
	server, _ := newFakeSite(t, "http://example.invalid")

	pages, err := Crawl(context.Background(), server.URL+"/", 3, time.Millisecond)
	if err != nil {
		t.Fatalf("Crawl: %v", err)
	}

	if len(pages) != 3 {
		t.Errorf("got %d pages, want 3", len(pages))
	}
}
