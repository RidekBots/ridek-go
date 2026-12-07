package ssx

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/ridekbots/ridek-go/internal/transport"
)

// DeviceResult is the device a session with the asked choices runs on,
// who it presents itself as, and what the answer's headers say.
type DeviceResult struct {
	DeviceIdentity

	Meta transport.Meta
}

// ProfileListResult is every device choice a session may make, and what
// the answer's headers say.
type ProfileListResult struct {
	ProfileList

	Meta transport.Meta
}

// Device returns the device a session with these choices runs on, so the
// client can load the page as it before the session starts; the zero
// DeviceChoices gives the default device. With a Seed, it is the device
// that seed gives; without one, the server draws a seed, which
// result.Device.Seed carries. Pass result.Device to Session. It is free,
// and retried.
func (c *Client) Device(ctx context.Context, choices DeviceChoices) (*DeviceResult, error) {
	query, err := deviceQuery(choices)
	if err != nil {
		return nil, err
	}

	call := transport.Call{
		Method:      http.MethodGet,
		Path:        devicePath(choices.Seed),
		Query:       query,
		IsRetryable: true,
	}

	var device DeviceIdentity

	meta, err := c.call(ctx, call, &device)
	if err != nil {
		return nil, err
	}

	result := &DeviceResult{
		DeviceIdentity: device,
		Meta:           meta,
	}

	return result, nil
}

// ListProfiles returns the device choices a session may make: every
// profile offered, with its kind and the regions it serves, and the kinds
// and regions of them all. It is free, and retried.
func (c *Client) ListProfiles(ctx context.Context) (*ProfileListResult, error) {
	call := transport.Call{
		Method:      http.MethodGet,
		Path:        "/v1/profiles",
		IsRetryable: true,
	}

	var profiles ProfileList

	meta, err := c.call(ctx, call, &profiles)
	if err != nil {
		return nil, err
	}

	result := &ProfileListResult{
		ProfileList: profiles,
		Meta:        meta,
	}

	return result, nil
}

// devicePath is the path Device calls: the device a seed gives, or,
// without a seed, a device whose seed the server draws.
func devicePath(seed Seed) string {
	if seed == 0 {
		return "/v1/devices"
	}

	return "/v1/devices/" + seed.String()
}

// deviceQuery writes a device's choices as the query Device sends, its
// region in canonical form.
func deviceQuery(choices DeviceChoices) (url.Values, error) {
	region, err := ParseRegion(string(choices.Region))
	if err != nil {
		return nil, err
	}

	query := url.Values{}

	named := map[string]string{
		"profile":       choices.Profile,
		"kind":          string(choices.Kind),
		"region":        string(region),
		"guestLocation": choices.GuestLocation,
	}

	for name, choice := range named {
		if choice != "" {
			query.Set(name, choice)
		}
	}

	if choices.AllowModeled {
		query.Set("allowModeled", strconv.FormatBool(true))
	}

	return query, nil
}
