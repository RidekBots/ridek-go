package ssx

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/ridekbots/ridek-go"
)

// DeviceResult is the device a session with the asked choices runs on,
// who it presents itself as, and what the answer's headers say.
type DeviceResult struct {
	DeviceIdentity

	Meta ridek.Meta
}

// ProfileListResult is every device choice a session may make, and what
// the answer's headers say.
type ProfileListResult struct {
	ProfileList

	Meta ridek.Meta
}

// GetDevice returns the device a session with these choices runs on, so
// the client can load the page as it before the session starts. With a
// Seed, it is the device that seed gives; without one, the server draws
// a seed, which result.Device.Seed carries. Send result.Device back as
// StartSession.Device. It is free, and retried.
func (c *Client) GetDevice(ctx context.Context, request GetDevice) (*DeviceResult, error) {
	query, err := deviceQuery(request)
	if err != nil {
		return nil, err
	}

	call := ridek.Call{
		Method:      http.MethodGet,
		Path:        devicePath(request.Seed),
		Query:       query,
		IsRetryable: true,
	}

	var device DeviceIdentity

	meta, err := c.do(ctx, call, &device)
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
	call := ridek.Call{
		Method:      http.MethodGet,
		Path:        "/v1/profiles",
		IsRetryable: true,
	}

	var profiles ProfileList

	meta, err := c.do(ctx, call, &profiles)
	if err != nil {
		return nil, err
	}

	result := &ProfileListResult{
		ProfileList: profiles,
		Meta:        meta,
	}

	return result, nil
}

// devicePath is the path GetDevice calls: the device a seed gives, or,
// without a seed, a device whose seed the server draws.
func devicePath(seed Seed) string {
	if seed == 0 {
		return "/v1/devices"
	}

	return "/v1/devices/" + seed.String()
}

// deviceQuery writes a device's choices as the query GetDevice sends, its
// region in canonical form.
func deviceQuery(request GetDevice) (url.Values, error) {
	region, err := ParseRegion(string(request.Region))
	if err != nil {
		return nil, err
	}

	query := url.Values{}

	choices := map[string]string{
		"profile":       request.Profile,
		"kind":          string(request.Kind),
		"region":        string(region),
		"guestLocation": request.GuestLocation,
	}

	for name, choice := range choices {
		if choice != "" {
			query.Set(name, choice)
		}
	}

	if request.AllowModeled {
		query.Set("allowModeled", strconv.FormatBool(true))
	}

	return query, nil
}
