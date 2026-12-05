# Repository guidance

- This is the official Go client of Ridek's APIs: one module, `github.com/ridekbots/ridek-go`, for every API. It depends only on the standard library; keep it that way.
- The root package, `ridek`, is what every API shares: the `Client` and its options, the transport (`transport.go`: calls, timeouts, retries), `Meta`, `Error`, and `contract_gen.go`, generated from the contract every API shares (the error body, the shared codes and their sentinels, the headers). Keep every API's names out of the root.
- Each API is a package of its own, named for it, as `ssx/`: its `contract_gen.go`, generated from the API's contract, and its calls, made through `ridek.Client.Do` (`client.go` holds its `New`, `Option`s, and `DefaultBaseURL`). Adding an API is adding its package, its row in the README's table, and its section.
- Never edit a `contract_gen.go` by hand: change the contract it comes from, in its own private repository, and regenerate it there.
- Sentinel errors match by code (`ErrorCode()`), so `ridek.Error.Is` matches a sentinel of any package.
- A call is retried only when trying it again cannot change or charge anything twice (`Call.IsRetryable`); never mark a call that may be charged, or that changes a session, as retryable. The README states the rule.
- This repository is public. Code, comments, and the README describe only what a client sends and receives, never how the APIs produce their results.
- Expand every nonempty struct literal and keyed map literal, one field per line. Never add, write, run, or plan tests unless explicitly asked; `make vet`, `make lint`, and `make build` are the checks.
