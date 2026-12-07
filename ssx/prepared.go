package ssx

import (
	"time"
)

// Prepared is a request ready to send: wait Wait, then send its Method,
// URL, and Headers, in HeaderOrder when OrderKnown, with your body, and
// with your cookies for the URL when Cookies is CookiesSite.
type Prepared struct {
	Fetch

	Wait time.Duration

	// Beacon is the page's beacon while it is unanswered: send it, and
	// pass its answer to the next Prepare as an ActionBeacon.
	Beacon *Beacon

	// DeviceInfo is what a Target sign-in request's body carries, sent as
	// it is; nil for any other request.
	DeviceInfo *DeviceInfo
}

// preparedOf reads the request an outcome holds ready to send.
func preparedOf(outcome *Outcome) *Prepared {
	ready := outcome.Request.Ready

	prepared := &Prepared{
		Fetch:      ready.Fetch,
		Wait:       ready.SendAfter(),
		Beacon:     outcome.Beacon,
		DeviceInfo: outcome.Request.DeviceInfo,
	}

	return prepared
}

// SendAfter is how long after the answer the request may leave; zero once
// it is due.
func (r Ready) SendAfter() time.Duration {
	return time.Duration(r.SendAfterMS) * time.Millisecond
}
