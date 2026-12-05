package ssx

import (
	"context"
	"net/http"
	"net/url"

	"github.com/ridekbots/ridek-go"
)

// Session is a session on a page. Outcome and Meta are the latest call's,
// which Continue replaces. A Session is not safe for concurrent use: the
// API answers a call that races another on the same session with
// ErrSessionConflict.
type Session struct {
	ID      string
	Outcome *Outcome
	Meta    ridek.Meta

	client *Client
}

// StartSession starts a session on a page. With a Request, the answer
// holds that request ready to send, at session.Outcome.Request.Ready, and
// costs one unit, so the call is never retried; without one, it only
// loads the page, is free, and is retried.
func (c *Client) StartSession(ctx context.Context, request StartSession) (*Session, error) {
	call := ridek.Call{
		Method:      http.MethodPost,
		Path:        "/v1/sessions",
		Body:        request,
		IsRetryable: request.Request == nil,
	}

	var outcome Outcome

	meta, err := c.do(ctx, call, &outcome)
	if err != nil {
		return nil, err
	}

	session := &Session{
		ID:      outcome.Session.ID,
		Outcome: &outcome,
		Meta:    meta,
		client:  c,
	}

	return session, nil
}

// Continue applies what happened on the page since the last call, and
// returns the new outcome, which also becomes s.Outcome. With a Request,
// the outcome holds that request ready to send, and the call costs one
// unit. It is never retried: a call that may have reached the session is
// not repeated blindly.
func (s *Session) Continue(ctx context.Context, request Continue) (*Outcome, error) {
	call := ridek.Call{
		Method: http.MethodPost,
		Path:   s.path() + "/requests",
		Body:   request,
	}

	var outcome Outcome

	meta, err := s.client.do(ctx, call, &outcome)
	if err != nil {
		return nil, err
	}

	s.Outcome = &outcome
	s.Meta = meta

	return &outcome, nil
}

// End ends the session. A session also ends on its own after 30 minutes
// without a call. It is free, and retried.
func (s *Session) End(ctx context.Context) error {
	call := ridek.Call{
		Method:      http.MethodDelete,
		Path:        s.path(),
		IsRetryable: true,
	}

	meta, err := s.client.do(ctx, call, nil)
	if err != nil {
		return err
	}

	s.Meta = meta

	return nil
}

func (s *Session) path() string {
	return "/v1/sessions/" + url.PathEscape(s.ID)
}
