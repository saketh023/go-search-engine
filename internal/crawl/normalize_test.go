package crawl

import (
	"net/url"
	"testing"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "already normal", in: "http://example.com/a.html", want: "http://example.com/a.html"},
		{name: "uppercase scheme and host", in: "HTTP://Example.COM/a.html", want: "http://example.com/a.html"},
		{name: "path case is kept", in: "http://example.com/Lib/A.html", want: "http://example.com/Lib/A.html"},
		{name: "fragment dropped", in: "http://example.com/a.html#top", want: "http://example.com/a.html"},
		{name: "default http port", in: "http://example.com:80/a.html", want: "http://example.com/a.html"},
		{name: "default https port", in: "https://example.com:443/a.html", want: "https://example.com/a.html"},
		{name: "443 is not default for http", in: "http://example.com:443/a.html", want: "http://example.com:443/a.html"},
		{name: "80 is not default for https", in: "https://example.com:80/a.html", want: "https://example.com:80/a.html"},
		{name: "other port kept", in: "http://localhost:8000/a.html", want: "http://localhost:8000/a.html"},
		{name: "trailing index.html", in: "http://example.com/library/index.html", want: "http://example.com/library/"},
		{name: "root index.html", in: "http://example.com/index.html", want: "http://example.com/"},
		{name: "name only ends in index.html", in: "http://example.com/genindex.html", want: "http://example.com/genindex.html"},
		{name: "query kept", in: "http://example.com/search?q=go", want: "http://example.com/search?q=go"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(tc.in)
			if err != nil {
				t.Fatalf("parse %q: %v", tc.in, err)
			}

			if got := Normalize(u); got != tc.want {
				t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
