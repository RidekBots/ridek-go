package ridek

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Error is an error answer from an API. Match its case with errors.Is and
// the sentinel of its code, from this package for the codes every API
// shares, as errors.Is(err, ridek.ErrCreditsExhausted), or from the API's
// package for its own, as errors.Is(err, ssx.ErrSessionNotFound). Read it
// with errors.As.
type Error struct {
	// Status is the HTTP status, and Code names the case; Code is empty
	// for an answer without the API's error body. An API's own codes are
	// its package's Code values, as Code(ssx.CodeSessionNotFound).
	Status int
	Code   Code

	// Message is meant for a person.
	Message string

	// RequestID names the call, to quote when asking about it.
	RequestID string

	// RetryAfter is how long to wait before trying the call again, when
	// the answer says.
	RetryAfter time.Duration
}

// Error describes the answer.
func (e *Error) Error() string {
	text := fmt.Sprintf("ridek: %d %s: %s", e.Status, e.Code, e.Message)

	if e.RequestID != "" {
		text += " (request " + e.RequestID + ")"
	}

	return text
}

// Is reports whether target is the sentinel error of e's code, whichever
// package declares it.
func (e *Error) Is(target error) bool {
	sentinel, isSentinel := target.(interface{ ErrorCode() string })

	return isSentinel && e.Code != "" && sentinel.ErrorCode() == string(e.Code)
}

// errorOf reads an error answer: its body, when it is the API's error
// body, and its request ID and Retry-After.
func errorOf(answer answer) *Error {
	failure := &Error{
		Status:     answer.status,
		Message:    http.StatusText(answer.status),
		RequestID:  answer.meta.RequestID,
		RetryAfter: retryAfterOf(answer.header),
	}

	var body ErrorBody
	if err := json.Unmarshal(answer.body, &body); err == nil && body.Code != "" {
		failure.Code = body.Code
		failure.Message = body.Error
	}

	return failure
}
