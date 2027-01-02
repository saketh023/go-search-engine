// crawl frontier -> queue and scheduling component of WC
// - holds URLs waiting to be fetched
// - decides which page gets crawled next and when
package crawl

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"time"
)

func Crawl(ctx context.Context, start string, maxPages int, delay time.Duration) ([]RawPage, error) {

	base, err := url.Parse(start)
	if err != nil {
		return nil, fmt.Errorf("parse start URL %q: %w", start, err)
	}

	robots, err := FetchRobots(ctx, base)
	if err != nil {
		return nil, fmt.Errorf("fetch robots.txt: %w", err)
	}

	first := Normalize(base)
	firstURL, err := url.Parse(first)
	if err != nil {
		return nil, fmt.Errorf("parse normalized URL %q: %w", first, err)
	}
	// Normalize may change the host (case, default port), so take it from the result.
	hosts := map[string]bool{firstURL.Host: true}

	frontier := []string{first}
	seen := map[string]bool{first: true}

	ticker := time.NewTicker(delay)
	defer ticker.Stop()

	var pages []RawPage

	for len(frontier) > 0 && len(pages) < maxPages {
		current := frontier[0]
		frontier = frontier[1:]

		pageURL, err := url.Parse(current)
		if err != nil {
			log.Printf("skip %q: %v", current, err)
			continue
		}
		if !robots.TestAgent(pageURL.Path, "MiniSearchBot/1.0") {
			log.Printf("skip %q: disallowed by robots.txt", current)
			continue
		}

		<-ticker.C

		page, err := Fetch(ctx, current)
		if err != nil {
			log.Printf("fetch %q: %v", current, err)
			continue
		}
		if page.Status != http.StatusOK {
			log.Printf("fetch %q: status %d", current, page.Status)
			continue
		}
		pages = append(pages, page)

		for _, link := range ExtractLinks(pageURL, page.HTML) {
			u, err := url.Parse(link)
			if err != nil {
				continue
			}
			normalized := Normalize(u)
			next, err := url.Parse(normalized)
			if err != nil {
				continue
			}
			if !Allowed(next, hosts) || seen[normalized] {
				continue
			}
			seen[normalized] = true
			frontier = append(frontier, normalized)
		}
	}
	return pages, nil
}
