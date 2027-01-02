package crawl

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestFetchRobots(t *testing.T) {
	const rules = "User-agent: *\nDisallow: /private/\n"

	tests := []struct {
		name   string
		status int
		body   string
		path   string
		want   bool
	}{
		{name: "allowed path", status: 200, body: rules, path: "/a.html", want: true},
		{name: "disallowed path", status: 200, body: rules, path: "/private/a.html", want: false},
		{
			name:   "rules for our bot",
			status: 200,
			body:   "User-agent: MiniSearchBot\nDisallow: /a.html\n",
			path:   "/a.html",
			want:   false,
		},
		{name: "no robots.txt allows all", status: 404, body: "not found", path: "/private/a.html", want: true},
		{name: "server error allows nothing", status: 500, body: "oops", path: "/a.html", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/robots.txt" {
					t.Errorf("requested %q, want /robots.txt", r.URL.Path)
				}
				if r.UserAgent() != "MiniSearchBot/1.0" {
					t.Errorf("User-Agent = %q, want MiniSearchBot/1.0", r.UserAgent())
				}
				w.Header().Set("Content-Type", "text/plain")
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()

			// A page URL, not the root: FetchRobots must still ask for /robots.txt.
			base, err := url.Parse(server.URL + "/library/json.html")
			if err != nil {
				t.Fatalf("parse server URL: %v", err)
			}

			robots, err := FetchRobots(context.Background(), base)
			if err != nil {
				t.Fatalf("FetchRobots: %v", err)
			}

			if got := robots.TestAgent(tc.path, "MiniSearchBot/1.0"); got != tc.want {
				t.Errorf("TestAgent(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}
