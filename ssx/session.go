package ssx

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/ridekbots/ridek-go/internal/transport"
)

// errNoRequest is the failure of an answer to Prepare that holds no
// prepared request.
var errNoRequest = errors.New("ssx: the answer holds no prepared request")

// Session is a session on a page. Outcome and Meta are the latest call's.
// A Session is not safe for concurrent use: the API answers a call that
// races another on the same session with ErrSessionConflict.
type Session struct {
	// ID names the session once it has started.
	ID      string
	Outcome *Outcome
	Meta    transport.Meta

	client *Client

	// start is how the session starts, until it has.
	start StartSession
}

// Session returns a session on the page at pageURL, which you loaded as
// device, with the text of the page's loader. It makes no call: the first
// Prepare starts the session, and each later one continues it.
func (c *Client) Session(device Device, pageURL, loader string) *Session {
	session := &Session{
		client: c,
		start: StartSession{
			Device: device,
			Loader: loader,
			Page: Page{
				URL: pageURL,
			},
		},
	}

	return session
}

// StartSession starts a session with every choice StartSession offers;
// Session and Prepare cover most flows. With a Request, the answer holds
// that request ready to send, at session.Outcome.Request.Ready, and costs
// one unit, so the call is never retried; without one, it only loads the
// page, is free, and is retried.
func (c *Client) StartSession(ctx context.Context, request StartSession) (*Session, error) {
	session := &Session{
		client: c,
	}

	if err := session.begin(ctx, request); err != nil {
		return nil, err
	}

	return session, nil
}

// Prepare returns the request the page sends to method and requestURL,
// ready to send, after actions: what the visitor did on the page since
// the last call, such as a preset or the beacon's answer. The first
// Prepare starts the session. It costs one unit, so it is never retried.
func (s *Session) Prepare(ctx context.Context, method, requestURL string, actions ...Action) (*Prepared, error) {
	request := &Request{
		Method: method,
		URL:    requestURL,
	}

	if err := s.prepare(ctx, request, actions); err != nil {
		return nil, err
	}

	if s.Outcome.Request == nil {
		return nil, errNoRequest
	}

	return preparedOf(s.Outcome), nil
}

// Continue applies what happened on the page since the last call, and
// returns the new outcome, which also becomes s.Outcome; Prepare covers
// most flows. With a Request, the outcome holds that request ready to
// send, and the call costs one unit. It is never retried: a call that may
// have reached the session is not repeated blindly.
func (s *Session) Continue(ctx context.Context, request Continue) (*Outcome, error) {
	call := transport.Call{
		Method: http.MethodPost,
		Path:   s.path() + "/requests",
		Body:   request,
	}

	if err := s.apply(ctx, call); err != nil {
		return nil, err
	}

	return s.Outcome, nil
}

// End ends the session; a session that never started has nothing to end.
// A session also ends on its own after 30 minutes without a call. It is
// free, and retried.
func (s *Session) End(ctx context.Context) error {
	if s.ID == "" {
		return nil
	}

	call := transport.Call{
		Method:      http.MethodDelete,
		Path:        s.path(),
		IsRetryable: true,
	}

	meta, err := s.client.call(ctx, call, nil)
	if err != nil {
		return err
	}

	s.Meta = meta

	return nil
}

// prepare asks for request after actions: by starting the session, or by
// continuing it once it has started.
func (s *Session) prepare(ctx context.Context, request *Request, actions []Action) error {
	if s.ID != "" {
		_, err := s.Continue(ctx, Continue{
			Actions: actions,
			Request: request,
		})

		return err
	}

	start := s.start
	start.Actions = actions
	start.Request = request

	return s.begin(ctx, start)
}

// begin starts the session with request.
func (s *Session) begin(ctx context.Context, request StartSession) error {
	call := transport.Call{
		Method:      http.MethodPost,
		Path:        "/v1/sessions",
		Body:        request,
		IsRetryable: request.Request == nil,
	}

	if err := s.apply(ctx, call); err != nil {
		return err
	}

	s.ID = s.Outcome.Session.ID

	return nil
}

// apply makes a call that answers with an outcome, and keeps the outcome
// and its Meta.
func (s *Session) apply(ctx context.Context, call transport.Call) error {
	var outcome Outcome

	meta, err := s.client.call(ctx, call, &outcome)
	if err != nil {
		return err
	}

	s.Outcome = &outcome
	s.Meta = meta

	return nil
}

func (s *Session) path() string {
	return "/v1/sessions/" + url.PathEscape(s.ID)
}
