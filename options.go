package opennews

import "net/http"

const (
	defaultBaseURL = "https://ai.6551.io"
	defaultWSSURL  = "wss://ai.6551.io/open/news_wss"
	defaultMaxRows = 100
)

// Option configures the Client.
type Option func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithWSSURL overrides the default WebSocket URL.
func WithWSSURL(url string) Option {
	return func(c *Client) {
		c.wssURL = url
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithMaxRows sets the maximum rows per request (clamped to [1, 100]).
func WithMaxRows(n int) Option {
	return func(c *Client) {
		if n < 1 {
			n = 1
		}
		if n > 100 {
			n = 100
		}
		c.maxRows = n
	}
}
