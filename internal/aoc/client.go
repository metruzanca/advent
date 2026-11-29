package aoc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultBaseURL   = "https://adventofcode.com"
	defaultUserAgent = "github.com/metruzanca/advent"
	maxInputBytes    = 16 << 20
)

type Client struct {
	HTTP      *http.Client
	BaseURL   string
	Session   string
	UserAgent string
}

func New(session string) *Client {
	return &Client{
		HTTP:      &http.Client{Timeout: 30 * time.Second},
		BaseURL:   DefaultBaseURL,
		Session:   CleanSession(session),
		UserAgent: defaultUserAgent,
	}
}

// CleanSession accepts either the raw session token or a full "session=..."
// cookie value.
func CleanSession(session string) string {
	s := strings.TrimSpace(session)
	s = strings.TrimPrefix(s, "session=")
	return strings.TrimSpace(s)
}

func (c *Client) FetchInput(ctx context.Context, year, day int) ([]byte, error) {
	if c == nil || c.Session == "" {
		return nil, errors.New("AOC_SESSION is not set")
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = DefaultBaseURL
	}
	url := fmt.Sprintf("%s/%d/day/%d/input", base, year, day)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cookie", "session="+c.Session)
	ua := c.UserAgent
	if ua == "" {
		ua = defaultUserAgent
	}
	req.Header.Set("User-Agent", ua)

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download input for %d day %02d: %w", year, day, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxInputBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read input response: %w", err)
	}
	if len(body) > maxInputBytes {
		return nil, fmt.Errorf("input response for %d day %02d is larger than %d bytes", year, day, maxInputBytes)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		if len(body) == 0 {
			return nil, fmt.Errorf("input for %d day %02d is empty", year, day)
		}
		if looksLikeHTML(body) {
			return nil, fmt.Errorf("AOC_SESSION appears invalid or expired: the server returned an HTML page instead of input")
		}
		return body, nil
	case http.StatusBadRequest:
		return nil, fmt.Errorf("AOC_SESSION is invalid or the puzzle for %d day %02d is not available yet", year, day)
	case http.StatusNotFound:
		return nil, fmt.Errorf("puzzle for %d day %02d is not unlocked yet", year, day)
	case http.StatusTooManyRequests:
		return nil, fmt.Errorf("adventofcode.com rate limited the request; try again later")
	default:
		return nil, fmt.Errorf("adventofcode.com returned HTTP %d for %d day %02d: %s", resp.StatusCode, year, day, snippet(body))
	}
}

func looksLikeHTML(body []byte) bool {
	s := strings.ToLower(strings.TrimSpace(string(body)))
	return strings.HasPrefix(s, "<!doctype html") || strings.HasPrefix(s, "<html")
}

func snippet(body []byte) string {
	s := strings.TrimSpace(string(body))
	if len(s) > 200 {
		s = s[:200] + "..."
	}
	return strings.ReplaceAll(s, "\n", " ")
}
