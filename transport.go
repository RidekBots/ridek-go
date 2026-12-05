package ridek

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"time"
)

const (
	// maxAnswerBytes bounds an answer's body.
	maxAnswerBytes = 16 << 20

	// maxRetryAfter is the longest Retry-After a retry waits; a call told
	// to wait longer fails with its *Error.
	maxRetryAfter = time.Minute

	// firstBackoff and maxBackoff bound the wait before retrying a call
	// that could not be sent.
	firstBackoff = 500 * time.Millisecond
	maxBackoff   = 8 * time.Second
)

// Call is one call to an API, as each API's package makes it with Do.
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

// answer is one answer to a call.
type answer struct {
	status int
	header http.Header
	body   []byte
	meta   Meta
}

// Do makes the call, retrying it as its IsRetryable and the client's
// retries allow, and decodes its answer's JSON body into result, unless
// result is nil. It fails with an *Error when the API answers with one.
// Meta is what the last answer's headers say, even when the call failed.
func (c *Client) Do(ctx context.Context, call Call, result any) (Meta, error) {
	answered, err := c.do(ctx, call)
	if err != nil {
		return answered.meta, err
	}

	if result == nil {
		return answered.meta, nil
	}

	if err := json.Unmarshal(answered.body, result); err != nil {
		return answered.meta, fmt.Errorf("ridek: read the answer to %s %s: %w", call.Method, call.Path, err)
	}

	return answered.meta, nil
}

// do makes the call, retrying it as its retry policy allows, and returns
// its successful answer, or the error of the last try.
func (c *Client) do(ctx context.Context, call Call) (answer, error) {
	body, err := encodeBody(call.Body)
	if err != nil {
		return answer{}, err
	}

	for retry := 0; ; retry++ {
		answered, err := c.try(ctx, call, body)

		wait, shouldRetry := c.retryWait(call, retry, err)
		if !shouldRetry {
			return answered, err
		}

		if err := sleep(ctx, wait); err != nil {
			return answered, err
		}
	}
}

// try sends the call once, within the client's timeout, and reads its
// answer. An answer that is not a success is an *Error.
func (c *Client) try(ctx context.Context, call Call, body []byte) (answer, error) {
	if c.timeout > 0 {
		var cancel context.CancelFunc

		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	request, err := c.newRequest(ctx, call, body)
	if err != nil {
		return answer{}, err
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return answer{}, fmt.Errorf("ridek: %s %s: %w", call.Method, call.Path, err)
	}

	defer func() {
		_ = response.Body.Close()
	}()

	read, err := io.ReadAll(io.LimitReader(response.Body, maxAnswerBytes))
	if err != nil {
		return answer{}, fmt.Errorf("ridek: read the answer to %s %s: %w", call.Method, call.Path, err)
	}

	answered := answer{
		status: response.StatusCode,
		header: response.Header,
		body:   read,
		meta:   metaOf(response.Header),
	}

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return answered, errorOf(answered)
	}

	return answered, nil
}

func (c *Client) newRequest(ctx context.Context, call Call, body []byte) (*http.Request, error) {
	address := call.BaseURL + call.Path
	if len(call.Query) > 0 {
		address += "?" + call.Query.Encode()
	}

	request, err := http.NewRequestWithContext(ctx, call.Method, address, bodyReader(body))
	if err != nil {
		return nil, fmt.Errorf("ridek: %s %s: %w", call.Method, call.Path, err)
	}

	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")

	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	return request, nil
}

// bodyReader reads an encoded body, or nothing for a call without one.
func bodyReader(body []byte) io.Reader {
	if body == nil {
		return http.NoBody
	}

	return bytes.NewReader(body)
}

func encodeBody(body any) ([]byte, error) {
	if body == nil {
		return nil, nil
	}

	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("ridek: encode the request: %w", err)
	}

	return encoded, nil
}

// retryWait says whether a failed try is tried again, and after how long:
// a call that may be retried, while retries are left, when it was refused
// with 429 or 503 and a Retry-After of at most maxRetryAfter, or could not
// be sent at all.
func (c *Client) retryWait(call Call, retry int, err error) (time.Duration, bool) {
	if err == nil || !call.IsRetryable || retry >= c.maxRetries {
		return 0, false
	}

	if failure, isAnswer := errors.AsType[*Error](err); isAnswer {
		isBusy := failure.Status == http.StatusTooManyRequests || failure.Status == http.StatusServiceUnavailable
		isWaitable := failure.RetryAfter > 0 && failure.RetryAfter <= maxRetryAfter

		return failure.RetryAfter, isBusy && isWaitable
	}

	if isUnsent(err) {
		return backoff(retry), true
	}

	return 0, false
}

// isUnsent reports whether a call failed before any of it was sent: its
// connection could not be opened.
func isUnsent(err error) bool {
	if _, isLookup := errors.AsType[*net.DNSError](err); isLookup {
		return true
	}

	failure, isNetwork := errors.AsType[*net.OpError](err)

	return isNetwork && (failure.Op == "dial" || failure.Op == "proxyconnect")
}

// backoff is how long to wait before a retry of a call that could not be
// sent: a random part of a ceiling that doubles with each retry.
func backoff(retry int) time.Duration {
	ceiling := min(firstBackoff<<retry, maxBackoff)

	return ceiling/2 + rand.N(ceiling/2)
}

// sleep waits for wait, or until ctx ends.
func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return fmt.Errorf("ridek: wait to retry: %w", context.Cause(ctx))
	case <-timer.C:
		return nil
	}
}
