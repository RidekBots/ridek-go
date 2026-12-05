package ridek

import (
	"cmp"
	"net/http"
	"strconv"
	"strings"
	"time"
)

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

// metaOf reads an answer's Meta from its headers.
func metaOf(header http.Header) Meta {
	meta := Meta{
		RequestID: header.Get(HeaderRequestID),
		Credits: Credits{
			Remaining: integerOf(header.Get(HeaderCreditsRemaining)),
			Charged:   integerOf(header.Get(HeaderCreditsCharged)),
		},
		RateLimit: rateLimitOf(header),
	}

	return meta
}

// rateLimitOf reads the RateLimit header, "name";r=<left>;t=<seconds>,
// and the size of the limit it names from RateLimit-Policy.
func rateLimitOf(header http.Header) RateLimit {
	name, left, isGiven := parseLimitItem(header.Get(HeaderRateLimit))
	if !isGiven {
		return RateLimit{}
	}

	limit := RateLimit{
		Remaining: integerOf(left["r"]),
		Reset:     time.Duration(integerOf(left["t"])) * time.Second,
	}

	for item := range strings.SplitSeq(header.Get(HeaderRateLimitPolicy), ",") {
		policyName, policy, isPolicy := parseLimitItem(item)
		if !isPolicy || policyName != name {
			continue
		}

		limit.Limit = integerOf(cmp.Or(policy[PolicyBurstParameter], policy["q"]))
	}

	return limit
}

// parseLimitItem reads one item of a RateLimit field, "name";key=value,
// into its name and parameters.
func parseLimitItem(item string) (string, map[string]string, bool) {
	parts := strings.Split(strings.TrimSpace(item), ";")

	name, isQuoted := strings.CutPrefix(parts[0], `"`)
	name, isClosed := strings.CutSuffix(name, `"`)

	if !isQuoted || !isClosed {
		return "", nil, false
	}

	parameters := make(map[string]string, len(parts)-1)

	for _, parameter := range parts[1:] {
		key, value, _ := strings.Cut(strings.TrimSpace(parameter), "=")
		parameters[key] = value
	}

	return name, parameters, true
}

// retryAfterOf reads Retry-After in whole seconds; zero when absent.
func retryAfterOf(header http.Header) time.Duration {
	return time.Duration(integerOf(header.Get(HeaderRetryAfter))) * time.Second
}

// integerOf reads a decimal integer; zero when text is not one.
func integerOf(text string) int64 {
	value, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil {
		return 0
	}

	return value
}
