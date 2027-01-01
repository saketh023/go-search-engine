package crawl

import (
	"net/url"
	"strings"
)

func Allowed(u *url.URL, hosts map[string]bool) bool {
	isPage := u.Path == "" || strings.HasSuffix(u.Path, "/") || strings.HasSuffix(u.Path, ".html")
	return hosts[u.Host] && isPage
}
