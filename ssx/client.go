package ssx

import (
	"context"
	"strings"

	"github.com/ridekbots/ridek-go"
)

// DefaultBaseURL is where the SSX API answers.
const DefaultBaseURL = "https://api.ssx.but.sh"

// Client calls the SSX API with a ridek.Client's key and settings. It is
// safe for concurrent use.
type Client struct {
	client  *ridek.Client
	baseURL string
}

// Option configures a Client.
type Option func(*Client)

// New returns a client of the SSX API that calls it through client.
func New(client *ridek.Client, options ...Option) *Client {
	c := &Client{
		client:  client,
		baseURL: DefaultBaseURL,
	}

	for _, option := range options {
		option(c)
	}

	return c
}

// WithBaseURL calls the API at baseURL instead of DefaultBaseURL.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// do makes call at the client's base URL (ridek.Client.Do).
func (c *Client) do(ctx context.Context, call ridek.Call, result any) (ridek.Meta, error) {
	call.BaseURL = c.baseURL

	return c.client.Do(ctx, call, result)
}
