# Quindim

Quindim (once Proofreader, the name this folder keeps) is a grammar checker for the browser: a Chromium extension (`extension/`) sends the paragraphs being typed to a Go helper (`server/`) that asks `claude -p` with Haiku, or Haiku or Sonnet on a server, running on a Claude subscription. The helper runs on the person's computer as a native messaging host, installed by `quindim install`, or on a server with `quindim serve`. Windows and Linux are supported; macOS is not yet. An Android app (`android/`, Kotlin) checks through such a server as the system spell checker, from a bubble drawn by an accessibility service, and from the text menu. `docs/how-it-works.md` describes the flow.

## Restrictions

- Run the build and the tests of the part you changed when finished.
- The product is Quindim everywhere a person sees it. What no one sees keeps the old name, so existing installs keep working: this folder, the Go module, the native host `dev.marliere.proofreader`, the Android package and classes, the `proofreader-overlay` element, the `data-proofreader` opt-out and the `PROOFREADER_*` variables. The install moves what an install under the old name left.
- Builds and tests never use more than half of the machine. The `Makefile` of `server/` sets `GOMAXPROCS`, `go build -p` and `go test -p`; the extension runs vitest with half of the cores and `npm ci --maxsockets 4`; `android/gradle.properties` caps Gradle at six workers, a 3 GB heap and a 2 GB Kotlin daemon.
- Everything written to this repository is in English. The text the person sees in the extension comes from `extension/static/_locales/en` and `_locales/pt_BR` through `chrome.i18n`; a new text gets both. The installer's messages are in both languages too, and the reasons claude writes follow the browser's language. The Android app's texts live in `res/values` (English) and `res/values-pt-rBR`.
- Each backend has one package that alone starts its tool for a check: `server/internal/agent` for `claude`, `server/internal/codex` for `codex`, `server/internal/antigravity` for `agy`. A backend runs only on the person's subscription: it drops the variables that would bill an API key, refuses anything its tool reports as paid another way, and turns every tool of the agent off.
- For `claude`, on a server its environment is listed by hand; on a person's computer it is the session's environment passed through `agent.SessionEnv`, which drops every variable that signs in or bills another way. Never pass an environment that skipped one of the two.
- Code that differs per system lives in `_linux.go`, `_unix.go` and `_windows.go` files; `GOOS=windows go vet ./...` must pass.
- Claude's model is `haiku` or `sonnet`. Never a Fable model and never fast mode: both bill usage credits in print mode. Codex runs with its fast modes turned off.
- Nothing about a host lives in this repository: no address, token or access key. A person types a server's address and key in the extension's popup. Deployment files live with the server.
- Fixture data is real: a `claude` stream used in a test is a captured one, trimmed and with identifiers replaced.
- The extension never reads password, e-mail, number, phone, URL, card or one-time-code fields, nor code editors. The Android bubble leaves out password, e-mail, URL, number, phone and date fields.
- No comment in the code besides one short line stating the purpose of a function, type or package.
- Server logs go through `log/slog`, and only for start, stop and failures.
- `server/internal/memory` keeps fixes under SHA-256 fingerprints and never stores a sentence. Run the live quality test (`go test -tags live ./internal/runner/`, with `LIVE_AI_BACKEND` for an AI other than Claude) after changing the prompt, the schema, the input or the model, since the memory starts over with each of them; an AI enters only above 95% of the known errors.

## Documents

- `README.md` and `README.pt-BR.md`: what a person needs to install and use it, with the screenshots in `docs/images`; both change together.
- `docs/how-it-works.md`, `docs/helper.md`, `docs/server.md`, `docs/android.md`, `docs/development.md`: the technical details, in English.
- `server/docs/cli-contract.md`, `cli-contract-codex.md` and `cli-contract-antigravity.md`: the behavior of each AI's tool the service depends on.
