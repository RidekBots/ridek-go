// Package ssx holds the SSX API's calls and types, which a ridek.Client
// makes through its SSX field: get a device, load the page as it, and
// prepare each request the page sends.
//
//	device, err := client.SSX.Device(ctx, ssx.DeviceChoices{})
//	if err != nil {
//		return err
//	}
//
//	// Load the page as device.Identity.
//
//	session := client.SSX.Session(device.Device, pageURL, loader)
//	defer session.End(ctx)
//
//	ready, err := session.Prepare(ctx, http.MethodPost, requestURL)
//	if err != nil {
//		return err
//	}
//
//	time.Sleep(ready.Wait)
//
// SSX's own error codes have this package's sentinels, as
// errors.Is(err, ssx.ErrSessionNotFound). contract_gen.go is generated
// from the API's contract.
package ssx
