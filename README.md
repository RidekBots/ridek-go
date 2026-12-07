# ridek-go

The Go client of Ridek's APIs: one client and one API key for every API. It depends only on the standard library.

```sh
go get github.com/ridekbots/ridek-go
```

It needs Go 1.27 or later.

## SSX

SSX makes the requests a site's page sends ready to send: every header, in the browser's order, and when to send it. Your own HTTP client sends them.

```go
client := ridek.NewClient(os.Getenv("RIDEK_API_KEY"))

// 1. Get a device. The zero choices give the default device.
device, err := client.SSX.Device(ctx, ssx.DeviceChoices{})
if err != nil {
	return err
}

// 2. Load the page as device.Identity, and keep its loader's text.

// 3. Prepare the request you want to send.
session := client.SSX.Session(device.Device, pageURL, loader)
defer session.End(ctx)

ready, err := session.Prepare(ctx, http.MethodPost, cartURL, ssx.Action{
	Type: ssx.ActionPreset,
	Name: "add_to_cart",
	TCIN: "95011532",
})
if err != nil {
	return err
}

// 4. Wait, then send ready.Method, ready.URL, and ready.Headers, with your
// body and cookies.
time.Sleep(ready.Wait)
```

Call `Prepare` again for each next request; the first call starts the session and later ones continue it. Pass what the visitor did since the last call as actions, such as a preset or the beacon's answer:

```go
next, err := session.Prepare(ctx, http.MethodPost, cartURL, ssx.Action{
	Type:     ssx.ActionBeacon,
	Status:   200,
	Response: beaconAnswer,
})
if err != nil {
	return err
}
```

`ready.Beacon` is the page's beacon while it is unanswered: send it, and report its answer like this.

## Errors

Every call returns an error you can match with `errors.Is`:

```go
switch {
case errors.Is(err, ridek.ErrCreditsExhausted):
	// Add credits.
case errors.Is(err, ridek.ErrRateLimited):
	// Slow down.
case errors.Is(err, ssx.ErrSessionNotFound):
	// The session ended: start a new one.
case err != nil:
	return err
}
```

`ridek` has the errors every API shares, and `ssx` its own. Read the details of an error with `errors.AsType[*ridek.Error](err)`: its `Status`, `Code`, `Message`, and the `RequestID` to quote when asking about it.

Calls that can't be charged or change anything twice are retried for you; `Prepare` never is.

## Options

```go
client := ridek.NewClient(apiKey,
	ridek.WithHTTPClient(httpClient),
	ridek.WithTimeout(30*time.Second),
)
```

## More

- `client.SSX.Device` takes a `Seed` to get the same device again, and a `Kind`, `Profile`, or `Region` to choose another; `client.SSX.ListProfiles` lists them.
- `client.SSX.StartSession` and `session.Continue` take every option the API offers, for flows `Prepare` doesn't cover.
- Each result's `Meta`, and a session's after each call, has the request ID, the credits charged and left, and the rate limit.
