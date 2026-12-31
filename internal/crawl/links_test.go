package crawl

import (
	"net/url"
	"slices"
	"testing"
)

func TestExtractLinks(t *testing.T) {
	base, err := url.Parse("http://localhost:8000/x/b.html")
	if err != nil {
		t.Fatalf("parse base: %v", err)
	}

	tests := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "relative link",
			body: `<a href="c.html">c</a>`,
			want: []string{"http://localhost:8000/x/c.html"},
		},
		{
			name: "parent directory",
			body: `<a href="../a.html">a</a>`,
			want: []string{"http://localhost:8000/a.html"},
		},
		{
			name: "root relative",
			body: `<a href="/d.html">d</a>`,
			want: []string{"http://localhost:8000/d.html"},
		},
		{
			name: "absolute link to another host",
			body: `<a href="https://example.com/e.html">e</a>`,
			want: []string{"https://example.com/e.html"},
		},
		{
			name: "fragment is kept for Normalize to drop",
			body: `<a href="../a.html#top">top</a>`,
			want: []string{"http://localhost:8000/a.html#top"},
		},
		{
			name: "several links in document order",
			body: `<div><a href="1.html">1</a><p><a href="2.html">2</a></p></div>`,
			want: []string{"http://localhost:8000/x/1.html", "http://localhost:8000/x/2.html"},
		},
		{
			name: "anchor without href and non-anchor with href",
			body: `<a name="here">x</a><link href="style.css">`,
			want: nil,
		},
		{
			name: "unparseable href is skipped",
			body: `<a href="http://[bad">bad</a><a href="ok.html">ok</a>`,
			want: []string{"http://localhost:8000/x/ok.html"},
		},
		{
			name: "empty body",
			body: "",
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractLinks(base, tc.body)

			// slices.Equal treats a nil slice and an empty slice as equal.
			if !slices.Equal(got, tc.want) {
				t.Errorf("ExtractLinks(%q) = %q, want %q", tc.body, got, tc.want)
			}
		})
	}
}
