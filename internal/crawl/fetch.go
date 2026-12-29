package crawl

import (
	"context"
	"fmt"
	"io"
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
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return RawPage{}, fmt.Errorf("step DefaultClient Do() method: %w", err)
	}
	fetchedAt := time.Now()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return RawPage{}, fmt.Errorf("step read response body: %w", err)
	}
	defer response.Body.Close()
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
