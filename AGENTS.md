# Repository guidance

- This is the official Go client of Ridek's APIs: one module, `github.com/ridekbots/ridek-go`, for every API. It depends only on the standard library; keep it that way.
- Simplicity is the product: a customer makes one `ridek.NewClient` and reaches every API through its field, as `client.SSX`. Each API offers a short path for most flows (SSX: `Device`, `Session`, `Prepare`, `End`) and keeps its full calls beneath it. The README fits on one screen.
- The root package, `ridek`, is what every API shares: the `Client`, its options, and one field per API; the transport (`transport.go`: timeouts, retries); `Meta`, `Error`, and `contract_gen.go`, generated from the contract every API shares (the error body, the shared codes and their sentinels, the headers).
- `internal/transport` holds what the root and the APIs' packages both need, so the root can import them: `Call`, the `Do` function the root hands each API, and `Meta`, which the root re-exports as aliases.
- Each API is a package of its own, named for it, as `ssx/`: its `contract_gen.go`, generated from the API's contract, its `New(do transport.Do, baseURL string)` and `DefaultBaseURL`, and its calls. Adding an API is adding its package, its field on `Client`, made in `NewClient`, its `With<API>BaseURL` option, and its README section.
- Never edit a `contract_gen.go` by hand: change the contract it comes from, in its own private repository, and regenerate it there.
- Sentinel errors match by code (`ErrorCode()`), so `ridek.Error.Is` matches a sentinel of any package.
- A call is retried only when trying it again cannot change or charge anything twice (`transport.Call.IsRetryable`); never mark a call that may be charged, or that changes a session, as retryable. The README states the rule.
- This repository is public. Code, comments, and the README describe only what a client sends and receives, never how the APIs produce their results.
- Expand every nonempty struct literal and keyed map literal, one field per line. Never add, write, run, or plan tests unless explicitly asked; `make vet`, `make lint`, and `make build` are the checks.
