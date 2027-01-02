package crawl

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/temoto/robotstxt"
)

func FetchRobots(ctx context.Context, base *url.URL) (*robotstxt.RobotsData, error) {
	ref := &url.URL{Path: "/robots.txt"}
	robotsUrl := base.ResolveReference(ref).String()

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, robotsUrl, nil)

	if err != nil {
		return nil, fmt.Errorf("step NewRequestWithContext: %w", err)
	}
	request.Header.Set("User-Agent", "MiniSearchBot/1.0")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("step DefaultClient Do() method: %w", err)
	}
	defer response.Body.Close()

	return robotstxt.FromResponse(response)
}
