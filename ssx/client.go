package ssx

import (
	"context"

	"github.com/ridekbots/ridek-go/internal/transport"
)

// DefaultBaseURL is where the SSX API answers.
const DefaultBaseURL = "https://api.ssx.but.sh"

// Client calls the SSX API. Use a ridek.Client's SSX field, which shares
// the client's key and settings. It is safe for concurrent use.
type Client struct {
	do      transport.Do
	baseURL string
}

// New returns a client of the SSX API that makes its calls with do, at
// baseURL. ridek.NewClient makes it for you, as its SSX field.
func New(do transport.Do, baseURL string) *Client {
	client := &Client{
		do:      do,
		baseURL: baseURL,
	}

	return client
}

// call makes call at the client's base URL.
func (c *Client) call(ctx context.Context, call transport.Call, result any) (transport.Meta, error) {
	call.BaseURL = c.baseURL

	return c.do(ctx, call, result)
}
