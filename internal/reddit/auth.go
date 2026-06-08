package reddit

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const tokenEndpoint = "https://www.reddit.com/api/v1/access_token"

// authenticator manages an app-only token (client_credentials grant) in memory,
// with automatic refresh before expiration. Read-only:
// no username/password, no persistent refresh token.
type authenticator struct {
	http         *http.Client
	userAgent    string
	clientID     string
	clientSecret string
	log          Logger

	mu      sync.Mutex
	access  string
	expires time.Time
}

func newAuthenticator(h *http.Client, ua, id, secret string, log Logger) *authenticator {
	if log == nil {
		log = nopLogger{}
	}
	return &authenticator{
		http:         h,
		userAgent:    ua,
		clientID:     id,
		clientSecret: secret,
		log:          log,
	}
}

// token returns a valid access token, refreshing it if necessary.
func (a *authenticator) token(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Safety margin: refresh 60s before the actual expiration.
	if a.access != "" && time.Until(a.expires) > 60*time.Second {
		return a.access, nil
	}
	if err := a.refresh(ctx); err != nil {
		return "", err
	}
	return a.access, nil
}

func (a *authenticator) refresh(ctx context.Context) error {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("building token request: %w", err)
	}
	req.SetBasicAuth(a.clientID, a.clientSecret)
	req.Header.Set("User-Agent", a.userAgent)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	a.log.Printf("OAuth: requesting an app-only token (client_credentials)")
	resp, err := a.http.Do(req)
	if err != nil {
		return fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("reading token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		// Never log/return the raw body (it could contain sensitive hints).
		return fmt.Errorf("authentication refused (HTTP %d): check REDDIT_CLIENT_ID/SECRET", resp.StatusCode)
	}

	var tr struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
	}
	if err := json.Unmarshal(body, &tr); err != nil {
		return fmt.Errorf("decoding token response: %w", err)
	}
	if tr.Error != "" || tr.AccessToken == "" {
		return fmt.Errorf("invalid token response: %s", tr.Error)
	}

	a.access = tr.AccessToken
	a.expires = time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)
	a.log.Printf("OAuth: token obtained, expires in %ds", tr.ExpiresIn)
	return nil
}
