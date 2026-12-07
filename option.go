package ridek

import (
	"net/http"
	"strings"
	"time"
)

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient sends every call with httpClient, which the Client
// borrows and never changes. Nil restores the default client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient == nil {
			httpClient = &http.Client{}
		}

		c.httpClient = httpClient
	}
}

// WithTimeout bounds each attempt of a call, from sending it to reading
// its answer; the call's context bounds the whole call. Zero or less
// leaves attempts to the context alone. Default: 60 seconds.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		c.timeout = timeout
	}
}

// WithSSXBaseURL calls SSX at baseURL instead of ssx.DefaultBaseURL.
func WithSSXBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURLs.ssx = strings.TrimRight(baseURL, "/")
	}
}
