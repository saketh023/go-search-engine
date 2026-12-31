package crawl

import (
	"net/url"
	"strings"
)

func Normalize(u *url.URL) string {
	c := *u
	c.Scheme = strings.ToLower(u.Scheme)
	c.Host = strings.ToLower(u.Host)
	if strings.HasSuffix(c.Host, ":80") && c.Scheme == "http" {
		c.Host = strings.TrimSuffix(c.Host, ":80")
	}
	if strings.HasSuffix(c.Host, ":443") && c.Scheme == "https" {
		c.Host = strings.TrimSuffix(c.Host, ":443")
	}

	c.Fragment = ""
	if strings.HasSuffix(c.Path, "/index.html") {
		c.Path = strings.TrimSuffix(c.Path, "index.html")
	}
	return c.String()
}
