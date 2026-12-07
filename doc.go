// Package ridek is the Go client of Ridek's APIs. One Client, made with
// your API key, calls every API through its field:
//
//	client := ridek.NewClient(os.Getenv("RIDEK_API_KEY"))
//
//	device, err := client.SSX.Device(ctx, ssx.DeviceChoices{})
//
// Every call takes a context, and fails with an *Error when the API
// answers with one. Calls that cannot be charged or change anything twice
// are retried for you. contract_gen.go is generated from what every API
// answers alike.
package ridek
