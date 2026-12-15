package tools

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// httpTimeout bounds a single request, including redirects.
	httpTimeout = 10 * time.Second
	// maxResponseBody limits how much of a response is read into memory.
	// Articles are markdown; a few MB is generous.
	maxResponseBody = 5 << 20
	// expectedHost is the only host outbound requests may hit.
	expectedHost = "liam.network"
)

// sharedHTTPClient is safe for concurrent use. Redirects are rejected outright:
// responses come from a fixed origin we control, so any redirect is treated as
// suspicious rather than followed.
var sharedHTTPClient = &http.Client{
	Timeout: httpTimeout,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return errors.New("redirects are not allowed")
	},
}

// SharedHTTPClient exposes the hardened HTTP client used for outbound fetches.
func SharedHTTPClient() *http.Client {
	return sharedHTTPClient
}

// GetFromLiamNetwork performs a GET against a URL that must already be under
// https://liam.network/, reads at most maxResponseBody bytes, and enforces the
// final URL's scheme and host as defence in depth.
func GetFromLiamNetwork(ctx context.Context, rawURL string) (*http.Response, io.ReadCloser, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, nil, errors.New("invalid url")
	}
	if !strings.EqualFold(u.Hostname(), expectedHost) || u.Scheme != "https" {
		return nil, nil, errors.New("unexpected host or scheme")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, nil, err
	}
	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	// Wrap the body so callers reading it all cannot exceed the cap.
	return resp, io.NopCloser(io.LimitReader(resp.Body, maxResponseBody)), nil
}
