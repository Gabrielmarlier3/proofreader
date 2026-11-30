# proofreader

Grammar checker for the browser in the spirit of LanguageTool: while you type in any site, the paragraphs that changed go to Claude Haiku, and the errors come back underlined with a suggestion and a short reason in Brazilian Portuguese. It runs on a Claude subscription through `claude -p`, never on a paid API key.

Personal use only: the extension is loaded unpacked and never published, because routing other people's text through a subscription login is against its terms.

## How a check flows

```
field → content script → service worker → POST /v1/check → pool → claude -p (Haiku, no tools, JSON Schema)
```

- **Content script** (`extension/src/content`): reads textareas, text inputs and contenteditable hosts. It never reads password, e-mail, number, phone, URL, card or one-time-code fields, read-only fields or code editors (CodeMirror, Monaco, Ace). After one second without typing it sends the lines that changed, the one under the caret first: at most three lines or 1500 characters per request, and two requests at a time, so a long pasted text gets underlined bit by bit. Underlines, the badge of the field, the card of one issue and the list of all of them live in a closed shadow root that never takes focus from the field. "Aplicar" goes through `execCommand("insertText")`, so Ctrl+Z and page frameworks see it as typing.
- **Service worker** (`extension/src/background.ts`): keeps the address and the key, caches the issues of each paragraph, cancels a request whose lines no longer exist, and shows the count on the toolbar icon.
- **Server** (`server/`): checks the bearer key, caps checks per hour, and hands the paragraphs to a `claude` process that was started ahead of time. Each process serves one check and is closed, so no context leaks from one text to another. The excerpt claude marks must really be in the paragraph; the server places it in UTF-16 offsets, the unit of JavaScript strings, and drops overlaps and anything it cannot find.

## Subscription only

- `claude` receives exactly the environment listed in `server/cmd/proofreader/main.go`, never the one of the parent process, so an `ANTHROPIC_API_KEY` cannot reach it.
- The model is `haiku` or `sonnet`. Fable models and fast mode bill usage credits in print mode and cannot be configured.
- Each check is verified on the stream: the key source must be `none`, the model must be the configured one, and the check must not be billed as usage beyond the plan. Otherwise the server refuses every check until it restarts.
- `CHECKS_PER_HOUR` caps how much of the plan the extension can use.

## Server

### API

```
POST /v1/check
Authorization: Bearer <access key>
{"paragraphs": ["Eu vou na praia amanha."]}

200 {"paragraphs": [{"issues": [{"start": 16, "end": 22, "original": "amanha", "suggestion": "amanhã", "kind": "spelling", "reason": "..."}]}]}
```

At most 20 paragraphs of 2000 characters and 64 KB per request. Errors: `401 unauthorized`, `400 invalid_request`, `413 too_large`, `429 rate_limited`, `429 subscription_limit` (with `resets_at` when known), `503 billing_guard`, `502 check_failed`. `GET /health` answers 200 without a key.

### Configuration

Every key is required.

| Key | Meaning |
|---|---|
| `PORT` | Port of the HTTP server |
| `ACCESS_KEY_FILE` | File with the bearer key the extension sends, at least 32 characters |
| `CLAUDE_BINARY` | Path of the `claude` binary |
| `CLAUDE_MODEL` | `haiku` or `sonnet` |
| `CLAUDE_TOKEN_FILE` | File with the token printed by `claude setup-token` |
| `CLAUDE_HOME` | Writable directory used as home, config directory and working directory of `claude` |
| `CHECKS_PER_HOUR` | Checks accepted per hour |
| `WARM_PROCESSES` | `claude` processes kept started and waiting, from 0 to 4 |

### Commands

```
make build        binary for this machine
make release      static binary for linux/arm64
make vet
make test         no network, no real claude
make live-binary  the live test of internal/agent as a linux/arm64 binary
```

Builds and tests use half of the machine. The live test (`-tags live`) starts real `claude` processes and spends subscription usage; it reads `LIVE_CLAUDE_BINARY`, `LIVE_CLAUDE_MODEL`, `LIVE_CLAUDE_HOME`, and either `LIVE_CLAUDE_TOKEN_FILE` or `LIVE_CLAUDE_CONFIG_DIR`.

## Extension

Manifest V3 for Chromium browsers (Brave, Chrome).

```
cd extension
npm ci --maxsockets 4
npm test
npm run typecheck
PROOFREADER_SERVER_URL=https://<server> PROOFREADER_ACCESS_KEY_FILE=<file with the key> npm run build
```

The build writes `dist/`, which git ignores: the address goes into `host_permissions` of `dist/manifest.json`, and the address and the key into `dist/config.json`, copied into the settings on install. Without them the extension asks for both in its options page. Load `dist/` at `brave://extensions` (or `chrome://extensions`) with developer mode on, "Load unpacked".

The popup turns checking off everywhere or on the current site and shows the result of the last check. Google Docs draws its text on a canvas and is not supported.

## Documents

- `server/docs/cli-contract.md`: the `claude -p` behavior the server depends on, and measured times and memory.
