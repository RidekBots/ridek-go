// Package ridek is the Go client of Ridek's APIs. One Client, made with
// your API key, calls every API; each API has a package of its own that
// takes it:
//
//	client := ridek.NewClient(os.Getenv("RIDEK_API_KEY"))
//	api := ssx.New(client)
//
// Every call takes a context, and fails with an *Error when the API
// answers with one. Match the codes every API shares with this package's
// sentinels, as errors.Is(err, ridek.ErrCreditsExhausted), and an API's
// own codes with its package's. A call that cannot be charged or change
// anything twice is retried on 429 and 503 with Retry-After, and when it
// could not be sent; no other call is retried. contract_gen.go is
// generated from what every API answers alike.
package ridek
