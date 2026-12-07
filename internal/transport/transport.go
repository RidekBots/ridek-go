// Package transport is what the client and every API's package share: a
// call, the function that makes it, and what its answer's headers say.
// The ridek package makes calls; an API's package describes them.
package transport

import (
	"context"
	"net/url"
	"time"
)

// Call is one call to an API.
type Call struct {
	// BaseURL is where the API answers, and Path the call's path under it.
	BaseURL string
	Method  string
	Path    string
	Query   url.Values

	// Body is encoded as the call's JSON body; nil sends none.
	Body any

	// IsRetryable reports whether the call may be tried again: only a
	// call that changes nothing the caller could notice twice and cannot
	// be charged for.
	IsRetryable bool
}

// Do makes a call, retrying it as its IsRetryable allows, and decodes its
// answer's JSON body into result, unless result is nil. Meta is what the
// last answer's headers say, even when the call failed.
type Do func(ctx context.Context, call Call, result any) (Meta, error)

// Meta is what an answer's headers say about the call: its request ID,
// what it cost, and where the key stands against its limits. A number the
// answer does not give is zero.
type Meta struct {
	RequestID string
	Credits   Credits
	RateLimit RateLimit
}

// Credits are what a call cost and what the account has left, in credits.
type Credits struct {
	Remaining int64
	Charged   int64
}

// RateLimit is what is left of the key's tightest limit: Limit is its
// size, the burst of a request rate or the units of a daily cap,
// Remaining what is left of it, and Reset how long until all of it is
// back.
type RateLimit struct {
	Limit     int64
	Remaining int64
	Reset     time.Duration
}
