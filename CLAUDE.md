# proofreader

Grammar checker for the browser: a Chromium extension (`extension/`) sends the paragraphs being typed to a Go service (`server/`) that asks `claude -p` with Haiku, running on a Claude subscription. `README.md` describes the flow.

## Restrictions

- Run the build and the tests of the part you changed when finished.
- Builds and tests never use more than half of the machine. The `Makefile` of `server/` sets `GOMAXPROCS`, `go build -p` and `go test -p`; the extension runs vitest with half of the cores and `npm ci --maxsockets 4`.
- Everything written to this repository is in English. The text the person sees in the extension (popup, options, cards) is in Brazilian Portuguese, and so are the reasons claude writes.
- `server/internal/agent` is the only package that starts `claude`. Its environment is listed by hand and never inherited, because an API key in it would bill outside the subscription.
- The model is `haiku` or `sonnet`. Never a Fable model and never fast mode: both bill usage credits in print mode.
- Nothing about a host lives in this repository: no address, token or access key. The address and the key reach the extension at build time, into `extension/dist/`, which git ignores. Deployment files live with the server.
- Fixture data is real: a `claude` stream used in a test is a captured one, trimmed and with identifiers replaced.
- The extension never reads password, e-mail, number, phone, URL, card or one-time-code fields, nor code editors.
- No comment in the code besides one short line stating the purpose of a function, type or package.
- Server logs go through `log/slog`, and only for start, stop and failures.

## Documents

- `server/docs/cli-contract.md`: the `claude -p` behavior the service depends on.
