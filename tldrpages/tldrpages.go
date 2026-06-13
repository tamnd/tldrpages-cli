// Package tldrpages is the library behind the tldr command line:
// the HTTP client, request shaping, and the typed data models for tldr-pages.
//
// The Client here is the spine every command shares. It sets a real
// User-Agent, paces requests so a busy session stays polite, and retries the
// transient failures (429 and 5xx) that any public site throws under load.
package tldrpages

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultUserAgent identifies the client to the tldr-pages raw content server.
const DefaultUserAgent = "tldr/dev (+https://github.com/tamnd/tldrpages-cli)"

// DefaultBaseURL is the raw GitHub URL for the tldr-pages repository.
const DefaultBaseURL = "https://raw.githubusercontent.com/tldr-pages/tldr/main"

// DefaultIndexURL is where the latest tldr-pages index.json lives.
// The index is published as a release asset, not in the raw tree.
const DefaultIndexURL = "https://github.com/tldr-pages/tldr/releases/latest/download/index.json"

// KnownPlatforms is the canonical list of tldr-pages platforms.
var KnownPlatforms = []string{"common", "linux", "osx", "windows", "android", "sunos"}

// Config holds constructor parameters for the Client.
type Config struct {
	BaseURL   string
	IndexURL  string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   DefaultBaseURL,
		IndexURL:  DefaultIndexURL,
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   5,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the tldr-pages raw content over HTTP.
type Client struct {
	http      *http.Client
	userAgent string
	baseURL   string
	indexURL  string
	rate      time.Duration
	retries   int

	last time.Time
}

// NewClient returns a Client configured from cfg.
func NewClient(cfg Config) *Client {
	indexURL := cfg.IndexURL
	if indexURL == "" {
		indexURL = DefaultIndexURL
	}
	return &Client{
		http:      &http.Client{Timeout: cfg.Timeout},
		userAgent: cfg.UserAgent,
		baseURL:   strings.TrimRight(cfg.BaseURL, "/"),
		indexURL:  indexURL,
		rate:      cfg.Rate,
		retries:   cfg.Retries,
	}
}

// Page represents a single tldr page.
type Page struct {
	Name        string `json:"name"`
	Platform    string `json:"platform"`
	Description string `json:"description"`
	Examples    int    `json:"examples"`
	URL         string `json:"url"`
	Content     string `json:"content"`
}

// Command represents an entry from the tldr index.
type Command struct {
	Name      string `json:"name"`
	Platforms string `json:"platforms"`
	URL       string `json:"url"`
}

// indexResponse is the shape of the tldr-pages index.json.
// As of v2+, targets is a list of objects with os/language fields.
type indexResponse struct {
	Commands []indexCommand `json:"commands"`
}

type indexCommand struct {
	Name    string        `json:"name"`
	// Platform is present in older index format.
	Platform []string     `json:"platform"`
	// Targets is present in the v2+ release index format.
	Targets []indexTarget `json:"targets"`
}

type indexTarget struct {
	OS       string `json:"os"`
	Language string `json:"language"`
}

// FetchPage fetches and parses a tldr page for the given name.
// It tries platforms in the given order and returns the first match.
// If platforms is empty, it uses the default order.
func (c *Client) FetchPage(ctx context.Context, name string, platforms []string) (*Page, error) {
	if len(platforms) == 0 {
		platforms = []string{"common", "linux", "osx", "windows", "android", "sunos"}
	}
	for _, platform := range platforms {
		url := fmt.Sprintf("%s/pages/%s/%s.md", c.baseURL, platform, name)
		body, err := c.get(ctx, url)
		if err != nil {
			// 404 = not on this platform, try next
			if isNotFound(err) {
				continue
			}
			return nil, err
		}
		page := parsePage(name, platform, string(body), url)
		return page, nil
	}
	return nil, fmt.Errorf("page %q not found on platforms %v", name, platforms)
}

// FetchIndex fetches the tldr-pages index.json and returns parsed Commands.
func (c *Client) FetchIndex(ctx context.Context) ([]Command, error) {
	body, err := c.get(ctx, c.indexURL)
	if err != nil {
		return nil, fmt.Errorf("fetch index: %w", err)
	}
	var idx indexResponse
	if err := json.Unmarshal(body, &idx); err != nil {
		return nil, fmt.Errorf("parse index: %w", err)
	}
	cmds := make([]Command, 0, len(idx.Commands))
	for _, ic := range idx.Commands {
		platforms := ic.platforms()
		platform := ""
		if len(platforms) > 0 {
			platform = platforms[0]
		}
		pageURL := fmt.Sprintf("%s/pages/%s/%s.md", c.baseURL, platform, ic.Name)
		cmds = append(cmds, Command{
			Name:      ic.Name,
			Platforms: strings.Join(platforms, ","),
			URL:       pageURL,
		})
	}
	return cmds, nil
}

// platforms returns the unique platform list for this command, preferring
// the v2+ targets format, falling back to the legacy platform field.
func (ic *indexCommand) platforms() []string {
	if len(ic.Targets) > 0 {
		seen := map[string]bool{}
		var out []string
		for _, t := range ic.Targets {
			if t.OS != "" && !seen[t.OS] {
				seen[t.OS] = true
				out = append(out, t.OS)
			}
		}
		return out
	}
	return ic.Platform
}

// parsePage parses the raw markdown content into a Page struct.
func parsePage(name, platform, content, rawURL string) *Page {
	p := &Page{
		Name:     name,
		Platform: platform,
		URL:      rawURL,
		Content:  content,
	}
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "> ") && p.Description == "" {
			p.Description = strings.TrimPrefix(line, "> ")
		}
		if strings.HasPrefix(line, "- ") {
			p.Examples++
		}
	}
	return p
}

// get fetches url, pacing and retrying as configured.
func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) (body []byte, retry bool, err error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, false, errNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

// pace blocks until at least Rate has passed since the previous request.
func (c *Client) pace() {
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
