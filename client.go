package ridek

import (
	"net/http"
	"time"

	"github.com/ridekbots/ridek-go/ssx"
)

const defaultTimeout = 60 * time.Second

// Client calls every API with one API key, each through its field, as
// client.SSX. It is safe for concurrent use; create one and reuse it.
type Client struct {
	// SSX starts sessions on a page and makes each request the page sends
	// ready to send.
	SSX *ssx.Client

	apiKey     string
	httpClient *http.Client
	timeout    time.Duration
	baseURLs   baseURLs
}

// baseURLs are where each API answers, when not at its default address.
type baseURLs struct {
	ssx string
}

// NewClient returns a client that calls every API with apiKey, configured
// by options.
func NewClient(apiKey string, options ...Option) *Client {
	client := &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{},
		timeout:    defaultTimeout,
		baseURLs: baseURLs{
			ssx: ssx.DefaultBaseURL,
		},
	}

	for _, option := range options {
		option(client)
	}

	client.SSX = ssx.New(client.do, client.baseURLs.ssx)

	return client
}
