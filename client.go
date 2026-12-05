package ridek

import (
	"net/http"
	"time"
)

const (
	defaultTimeout    = 60 * time.Second
	defaultMaxRetries = 2
)

// Client calls the APIs with one API key. It is safe for concurrent use;
// create one and reuse it, and give it to each API's package, as
// ssx.New(client).
type Client struct {
	apiKey     string
	httpClient *http.Client
	timeout    time.Duration
	maxRetries int
}

// NewClient returns a client that calls the APIs with apiKey, configured
// by options.
func NewClient(apiKey string, options ...Option) *Client {
	client := &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{},
		timeout:    defaultTimeout,
		maxRetries: defaultMaxRetries,
	}

	for _, option := range options {
		option(client)
	}

	return client
}
