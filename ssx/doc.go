// Package ssx is the client of the SSX API: it starts sessions on a page
// and returns each request the page sends, ready to send.
//
//	client := ridek.NewClient(os.Getenv("RIDEK_API_KEY"))
//	api := ssx.New(client)
//
//	session, err := api.StartSession(ctx, ssx.StartSession{
//		Loader: loader,
//		Page: ssx.Page{
//			URL: pageURL,
//		},
//		Request: &ssx.Request{
//			Method: http.MethodPost,
//			URL:    requestURL,
//		},
//	})
//	if err != nil {
//		return err
//	}
//
//	ready := session.Outcome.Request.Ready
//	time.Sleep(ready.SendAfter())
//
// Every call takes a context, and fails with a *ridek.Error when the API
// answers with one: match SSX's own codes with this package's sentinels,
// as errors.Is(err, ssx.ErrSessionNotFound), and those every API shares
// with ridek's. contract_gen.go is generated from the API's contract.
package ssx
