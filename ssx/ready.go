package ssx

import (
	"time"
)

// SendAfter is how long after the answer the request may leave; zero once
// it is due.
func (r Ready) SendAfter() time.Duration {
	return time.Duration(r.SendAfterMS) * time.Millisecond
}
