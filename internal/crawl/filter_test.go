package crawl

import (
	"net/url"
	"testing"
)

func TestAllowed(t *testing.T) {
	hosts := map[string]bool{"localhost:8000": true}

	tests := []struct {
		name string
		in   string
		want bool
	}{
		{name: "html page", in: "http://localhost:8000/library/json.html", want: true},
		{name: "directory", in: "http://localhost:8000/library/", want: true},
		{name: "empty path means root", in: "http://localhost:8000", want: true},
		{name: "query after html", in: "http://localhost:8000/search.html?q=go", want: true},
		{name: "image", in: "http://localhost:8000/logo.png", want: false},
		{name: "no extension and no slash", in: "http://localhost:8000/library", want: false},
		{name: "html only in query", in: "http://localhost:8000/get?page=a.html", want: false},
		{name: "other host", in: "http://example.com/a.html", want: false},
		{name: "same machine, other port", in: "http://localhost:9000/a.html", want: false},
		{name: "mailto link", in: "mailto:someone@example.com", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(tc.in)
			if err != nil {
				t.Fatalf("parse %q: %v", tc.in, err)
			}

			if got := Allowed(u, hosts); got != tc.want {
				t.Errorf("Allowed(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
