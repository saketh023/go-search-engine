package crawl

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"time"
)

func Fetch(ctx context.Context, url string) (RawPage, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return RawPage{}, fmt.Errorf("step NewRequestWithContext: %w", err)
	}
	request.Header.Set("User-Agent", "MiniSearchBot/1.0")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return RawPage{}, fmt.Errorf("step DefaultClient Do() method: %w", err)
	}
	defer response.Body.Close()

	const maxSize = 2 << 20
	fetchedAt := time.Now()
	limited := io.LimitReader(response.Body, maxSize+1)

	contentType := response.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return RawPage{}, fmt.Errorf("page %s: parse Content-Type %q: %w", url, contentType, err)
	}
	if mediaType != "text/html" {
		return RawPage{}, fmt.Errorf("page %s content is not html", url)
	}

	body, err := io.ReadAll(limited)
	if err != nil {
		return RawPage{}, fmt.Errorf("step read response body: %w", err)
	}
	if len(body) > maxSize {
		return RawPage{}, fmt.Errorf("page %s exceeds %d bytes", url, maxSize)
	}
	bodyString := string(body)
	status := response.StatusCode

	page := RawPage{
		URL:       url,
		Status:    status,
		FetchedAt: fetchedAt,
		HTML:      bodyString,
	}
	return page, nil
}

type RawPage struct {
	URL       string
	Status    int
	FetchedAt time.Time
	HTML      string
}
