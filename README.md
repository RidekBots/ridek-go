# ridek-go

The Go client of Ridek's APIs. One client and one API key call every API; each API has a package of its own. It depends only on the standard library.

| API | Package                             | Does                                                             |
| --- | ----------------------------------- | ---------------------------------------------------------------- |
| SSX | `github.com/ridekbots/ridek-go/ssx` | Starts sessions on a page and returns each request ready to send |

## Install

```sh
go get github.com/ridekbots/ridek-go
```

```go
import (
	"github.com/ridekbots/ridek-go"
	"github.com/ridekbots/ridek-go/ssx"
)
```

It needs Go 1.27 or later.

## SSX

### Quickstart

Make a client with your API key, and give it to the API's package. Get a device, start a session on the page you loaded as it, send the request it makes ready, and end the session. The device's seed is drawn for you, and `device.Device` carries it: pass it to `StartSession` to run the session on that device.

```go
client := ridek.NewClient(os.Getenv("RIDEK_API_KEY"))
api := ssx.New(client)

device, err := api.GetDevice(ctx, ssx.GetDevice{
	Kind:   ssx.KindMobile,
	Region: "US",
})
if err != nil {
	return err
}

// Load the page with device.Identity: its connection and headers.

session, err := api.StartSession(ctx, ssx.StartSession{
	Device: device.Device,
	Loader: loader,
	Page: ssx.Page{
		URL: pageURL,
	},
	Request: &ssx.Request{
		Method: http.MethodPost,
		URL:    requestURL,
	},
})
if err != nil {
	return err
}

ready := session.Outcome.Request.Ready

time.Sleep(ready.SendAfter())

// Send ready.Fetch: its method, URL, and headers in order, with your
// body and cookies.

if err := session.End(ctx); err != nil {
	return err
}
```

`ready.Fetch.Headers` is every header you set, in the browser's order when `ready.Fetch.OrderKnown`. `ready.Fetch.HeaderOrder` names every field in that order, your connection's included. `ready.Fetch.Cookies` says whether to send your cookies for the URL.

### Profiles and regions

`ListProfiles` lists the device choices a session may make: every profile, with its kind and the regions it serves, and the kinds and regions of them all.

```go
choices, err := api.ListProfiles(ctx)
if err != nil {
	return err
}

for _, profile := range choices.Profiles {
	log.Printf("%s is %s, in %v", profile.Profile, profile.Kind, profile.Regions)
}

log.Printf("kinds %v, regions %v", choices.Kinds, choices.Regions)
```

A region is a two-letter country code, such as `US`. You may write it in either case: every call sends it in upper case, and refuses anything but two letters before sending. A region the chosen profile or kind does not serve fails with `ssx.ErrNotSupported`. `ssx.KindMobile` and `ssx.KindDesktop` are the kinds known to this version; the API may offer others, which `ListProfiles` names.

### Reproduce a device

The same seed and choices always give the same device. Give `GetDevice` a seed, such as one a device carried earlier, to get that device again:

```go
again, err := api.GetDevice(ctx, ssx.GetDevice{
	Seed:   device.Device.Seed,
	Kind:   ssx.KindMobile,
	Region: "US",
})
if err != nil {
	return err
}
```

A seed is an `ssx.Seed`, an integer from 1 to 18446744073709551615, and the zero `Seed` leaves it out. The API writes it as a decimal string; `seed.String()` writes it so, and `ssx.ParseSeed` reads it back, so you can store it as text. A session's own seed, `session.Outcome.Session.Seed`, works the same way: send it as `StartSession.Seed` to get the same headers again from the same device and actions.

### Continue a session

`Continue` reports what happened on the page since the last call, such as the beacon's answer, and returns the next request ready to send. It also replaces `session.Outcome` and `session.Meta`.

```go
outcome, err := session.Continue(ctx, ssx.Continue{
	Actions: []ssx.Action{
		{
			Type:     ssx.ActionBeacon,
			Status:   200,
			Response: beaconAnswer,
		},
	},
	Request: &ssx.Request{
		Method: http.MethodPost,
		URL:    requestURL,
	},
})
if err != nil {
	return err
}

next := outcome.Request.Ready
```

A session takes one call at a time. A call that races another on the same session fails with `ssx.ErrSessionConflict`.

### Inspect a loader

`InspectLoader` tells whether sessions on a loader start at once, without starting one.

```go
loader, err := api.InspectLoader(ctx, ssx.InspectLoader{
	Loader: loaderText,
})
if err != nil {
	return err
}

if !loader.FetchesSeeded {
	// Load loader.SeededURL and send it as StartSession.Seeded.
}
```

`loader.ScriptToken` is the token the loader writes into `loader.SeededURL`.

## Errors

An error answer is a `*ridek.Error` with its `Status`, `Code`, `Message`, `RequestID`, and `RetryAfter`. Match its case with the sentinel of its code: `ridek`'s for the codes every API shares, and the API's package's for its own.

```go
_, err := session.Continue(ctx, request)

switch {
case errors.Is(err, ridek.ErrCreditsExhausted):
	// Add credits.
case errors.Is(err, ssx.ErrSessionNotFound):
	// Start a new session.
case err != nil:
	if failure, isAnswer := errors.AsType[*ridek.Error](err); isAnswer {
		log.Printf("request %s failed: %s", failure.RequestID, failure.Message)
	}

	return err
}
```

There is a sentinel for every code, and a `Code` constant for each: from `ridek.ErrInvalidRequest` to `ridek.ErrDailyCapReached` for the codes every API shares, and `ssx.ErrSessionNotFound`, `ssx.ErrSessionConflict`, `ssx.ErrNotSupported`, `ssx.ErrScriptUnavailable`, and `ssx.ErrPageVersionPreparing` for SSX's own. A failure without an answer, such as a refused connection or an ended context, is the `net/http` or `context` error, wrapped. A request refused before sending, such as one with a malformed region, fails with an error that says why.

## Retries

A call is retried only when trying it again cannot change or charge anything twice:

- SSX, retried: `GetDevice`, `ListProfiles`, `InspectLoader`, `End`, and `StartSession` without a `Request`.
- SSX, never retried: `Continue`, and `StartSession` with a `Request`, which may already have been charged.

A call that may be retried is tried again when it is answered `429` or `503` with a `Retry-After` of at most a minute, after that wait, and when its connection could not be opened, after a short backoff. Everything else fails at once. `ridek.WithMaxRetries(0)` turns retries off.

## Options

```go
client := ridek.NewClient(apiKey,
	ridek.WithHTTPClient(httpClient),
	ridek.WithTimeout(30*time.Second),
	ridek.WithMaxRetries(2),
)

api := ssx.New(client,
	ssx.WithBaseURL("https://api.ssx.but.sh"),
)
```

| Option                 | Default                  | Does                                                         |
| ---------------------- | ------------------------ | ------------------------------------------------------------ |
| `ridek.WithHTTPClient` | a new `*http.Client`     | The client every call is sent with                           |
| `ridek.WithTimeout`    | 60 seconds               | Bounds each try of a call; the context bounds the whole call |
| `ridek.WithMaxRetries` | 2                        | How many times a call that may be retried is tried again     |
| `ssx.WithBaseURL`      | `https://api.ssx.but.sh` | Where SSX answers                                            |

Every call takes a context. A `ridek.Client` is safe for concurrent use, and so is each API's client; create one and reuse it.

## Credits and limits

Every result carries the answer's `ridek.Meta`: in SSX, `result.Meta` for `GetDevice`, `ListProfiles`, and `InspectLoader`, and `session.Meta` for the latest call on a session.

```go
meta := session.Meta

log.Printf("request %s cost %d credits, %d left",
	meta.RequestID,
	meta.Credits.Charged,
	meta.Credits.Remaining,
)

log.Printf("%d left of the key's tightest limit, all back in %s",
	meta.RateLimit.Remaining,
	meta.RateLimit.Reset,
)
```

A number the answer does not give is zero. In SSX, a call that returns a request costs one unit; every other call is free.

## Generated types

The `contract_gen.go` files hold the APIs' request and answer types, their codes, and their sentinels: the root's what every API shares, and each API package's its own. They are generated from the APIs' contracts; do not edit them.
