package ssx

import (
	"context"
	"net/http"

	"github.com/ridekbots/ridek-go/internal/transport"
)

// LoaderResult is what a loader names, whether sessions on it start at
// once, and what the answer's headers say.
type LoaderResult struct {
	Loader

	Meta transport.Meta
}

// InspectLoader tells whether sessions on a loader start at once, without
// starting one. It is free, and retried.
func (c *Client) InspectLoader(ctx context.Context, request InspectLoader) (*LoaderResult, error) {
	call := transport.Call{
		Method:      http.MethodPost,
		Path:        "/v1/loaders",
		Body:        request,
		IsRetryable: true,
	}

	var loader Loader

	meta, err := c.call(ctx, call, &loader)
	if err != nil {
		return nil, err
	}

	result := &LoaderResult{
		Loader: loader,
		Meta:   meta,
	}

	return result, nil
}
