package crawl

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchSizeLimit(t *testing.T) {
	const limit = 2 << 20 // same 2 MB as in Fetch

	tests := []struct {
		name    string
		size    int
		wantErr bool
	}{
		{name: "exactly at the limit", size: limit, wantErr: false},
		{name: "one byte over", size: limit + 1, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				fmt.Fprint(w, strings.Repeat("a", tc.size))
			}))
			defer server.Close()

			got, err := Fetch(context.Background(), server.URL)

			if tc.wantErr {
				if err == nil {
					t.Errorf("size %d: got no error, want one", tc.size)
				}
				return
			}
			if err != nil {
				t.Fatalf("size %d: unexpected error: %v", tc.size, err)
			}
			if len(got.HTML) != tc.size {
				t.Errorf("len(HTML) = %d, want %d", len(got.HTML), tc.size)
			}
		})
	}
}

func TestFetchContentType(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		wantErr     bool
	}{
		{name: "html", contentType: "text/html", wantErr: false},
		{name: "html with charset", contentType: "text/html; charset=utf-8", wantErr: false},
		{name: "plain text", contentType: "text/plain", wantErr: true},
		{name: "image", contentType: "image/png", wantErr: true},
		{name: "malformed", contentType: ";", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				fmt.Fprint(w, "hello")
			}))
			defer server.Close()

			_, err := Fetch(context.Background(), server.URL)

			if gotErr := err != nil; gotErr != tc.wantErr {
				t.Errorf("Content-Type %q: error = %v, wantErr %v", tc.contentType, err, tc.wantErr)
			}
		})
	}
}

func TestFetch(t *testing.T) {
	body := "<html><body>hello</body></html>"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, body) // what the server sends back
	}))

	defer server.Close()

	got, err := Fetch(context.Background(), server.URL)
	if err != nil {
		t.Fatalf("Fetch function returned an error: %v", err)
	}

	if got.HTML != body {
		t.Errorf("HTML = %q, want %q", got.HTML, body)
	}

	if got.Status != http.StatusOK {
		t.Errorf("Status = %d, want %d", got.Status, http.StatusOK)
	}

	if got.URL != server.URL {
		t.Errorf("URL = %q, want %q", got.URL, server.URL)
	}
}

// server.URL is its address, something like http://127.0.0.1:54321
