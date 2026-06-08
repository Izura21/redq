package reddit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	baseOAuth     = "https://oauth.reddit.com"
	baseAnonymous = "https://www.reddit.com"

	defaultTimeout = 30 * time.Second
	maxRetries     = 3
	maxBodyBytes   = 16 << 20 // 16 MiB: guard against an abnormally large response.
)

// Logger is a minimal logger for verbose mode. The client never writes a secret to it.
type Logger interface {
	Printf(format string, args ...any)
}

type nopLogger struct{}

func (nopLogger) Printf(string, ...any) {}

// Client is a read-only HTTP wrapper over the Reddit API.
// It handles: mandatory User-Agent, base URL selection based on auth,
// honoring rate-limit headers, and retry with exponential backoff.
type Client struct {
	http         *http.Client
	userAgent    string
	auth         *authenticator // nil => anonymous mode
	log          Logger
	baseOverride string // if non-empty, forces the base URL (httptest tests)
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient injects an *http.Client (useful for httptest tests).
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// WithBaseURL forces the base URL. Intended for tests (httptest server);
// the scheme must stay https in production. The anonymous-mode .json suffix
// keeps being applied as long as no auth is configured.
func WithBaseURL(base string) Option { return func(c *Client) { c.baseOverride = base } }

// WithTimeout sets the global HTTP timeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if d > 0 {
			c.http.Timeout = d
		}
	}
}

// WithLogger enables verbose logging (without secrets).
func WithLogger(l Logger) Option {
	return func(c *Client) {
		if l != nil {
			c.log = l
		}
	}
}

// WithAuth enables app-only OAuth with the provided credentials.
// If either one is empty, the client stays in anonymous mode.
func WithAuth(clientID, clientSecret string) Option {
	return func(c *Client) {
		clientID = strings.TrimSpace(clientID)
		clientSecret = strings.TrimSpace(clientSecret)
		if clientID == "" || clientSecret == "" {
			return
		}
		c.auth = newAuthenticator(c.http, c.userAgent, clientID, clientSecret, c.log)
	}
}

// NewClient builds a Client. version is used to compose the User-Agent
// that complies with Reddit's requirements.
func NewClient(version string, opts ...Option) *Client {
	if version == "" {
		version = "dev"
	}
	c := &Client{
		http:      &http.Client{Timeout: defaultTimeout},
		userAgent: fmt.Sprintf("redq/%s (+https://github.com/Izura21/redq)", version),
		log:       nopLogger{},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Authenticated reports whether the client is in app-only OAuth mode.
func (c *Client) Authenticated() bool { return c.auth != nil }

// baseURL returns the base to use depending on the auth mode (or the test override).
func (c *Client) baseURL() string {
	if c.baseOverride != "" {
		return c.baseOverride
	}
	if c.auth != nil {
		return baseOAuth
	}
	return baseAnonymous
}

// getJSON performs a GET on path (+ query) and deserializes the body into out.
// In anonymous mode, ".json" is appended to the path if absent.
func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out any) error {
	endpoint, err := c.buildURL(path, query)
	if err != nil {
		return err
	}

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			wait := backoff(attempt)
			c.log.Printf("retry %d after %s", attempt, wait)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}

		body, retryAfter, err := c.doOnce(ctx, endpoint)
		if err != nil {
			lastErr = err
			var re *retryableError
			if errors.As(err, &re) {
				if retryAfter > 0 {
					c.log.Printf("rate-limited, server wait %s", retryAfter)
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(retryAfter):
					}
				}
				continue
			}
			return err // non-recoverable error
		}

		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("decoding Reddit response: %w", err)
		}
		return nil
	}
	return fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
}

func (c *Client) buildURL(path string, query url.Values) (string, error) {
	base := c.baseURL()
	if c.auth == nil {
		// Public endpoints: .json suffix (unless already present).
		if !strings.HasSuffix(path, ".json") {
			path += ".json"
		}
	}
	u, err := url.Parse(base + path)
	if err != nil {
		return "", fmt.Errorf("invalid url %q: %w", path, err)
	}
	// HTTPS required in production; the only tolerated http is an explicit test override.
	if u.Scheme != "https" && c.baseOverride == "" {
		return "", fmt.Errorf("non-https scheme refused: %s", u.Scheme)
	}
	if query != nil {
		u.RawQuery = query.Encode()
	}
	return u.String(), nil
}

// retryableError signals an error worth retrying.
type retryableError struct{ msg string }

func (e *retryableError) Error() string { return e.msg }

// doOnce executes a single request. It returns the body, an optional
// "retry-after" delay, and an error (of type *retryableError if retryable).
func (c *Client) doOnce(ctx context.Context, endpoint string) ([]byte, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	if c.auth != nil {
		token, err := c.auth.token(ctx)
		if err != nil {
			return nil, 0, fmt.Errorf("fetching token: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	c.log.Printf("GET %s", endpoint)
	resp, err := c.http.Do(req)
	if err != nil {
		// Network errors: retryable.
		return nil, 0, &retryableError{msg: fmt.Sprintf("http request: %v", err)}
	}
	defer resp.Body.Close()

	c.logRateLimit(resp)

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, 0, &retryableError{msg: fmt.Sprintf("reading body: %v", err)}
	}

	switch {
	case resp.StatusCode == http.StatusOK:
		return body, 0, nil
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, parseRetryAfter(resp), &retryableError{msg: "429 Too Many Requests"}
	case resp.StatusCode >= 500:
		return nil, 0, &retryableError{msg: fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode))}
	case resp.StatusCode == http.StatusNotFound:
		return nil, 0, fmt.Errorf("resource not found (404)")
	case resp.StatusCode == http.StatusForbidden:
		return nil, 0, fmt.Errorf("access denied (403): private/banned subreddit or rejected User-Agent")
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, 0, fmt.Errorf("unauthorized (401): invalid OAuth credentials")
	default:
		return nil, 0, fmt.Errorf("unexpected HTTP status: %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}
}

func (c *Client) logRateLimit(resp *http.Response) {
	rem := resp.Header.Get("X-Ratelimit-Remaining")
	reset := resp.Header.Get("X-Ratelimit-Reset")
	if rem != "" {
		c.log.Printf("rate-limit: remaining=%s reset=%ss", rem, reset)
	}
}

// parseRetryAfter reads the delay advised by the server (Retry-After header
// or X-Ratelimit-Reset), capped to a reasonable value.
func parseRetryAfter(resp *http.Response) time.Duration {
	if v := resp.Header.Get("Retry-After"); v != "" {
		if secs, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && secs >= 0 {
			return clampWait(time.Duration(secs) * time.Second)
		}
	}
	if v := resp.Header.Get("X-Ratelimit-Reset"); v != "" {
		if secs, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil && secs >= 0 {
			return clampWait(time.Duration(secs) * time.Second)
		}
	}
	return 0
}

func clampWait(d time.Duration) time.Duration {
	const maxWait = 60 * time.Second
	if d > maxWait {
		return maxWait
	}
	return d
}

// backoff computes a capped exponential delay for attempt n (>=1).
func backoff(attempt int) time.Duration {
	d := time.Duration(math.Pow(2, float64(attempt))) * 250 * time.Millisecond
	return clampWait(d)
}
