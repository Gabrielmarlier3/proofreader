# Your own server

`proofreader serve` is the same check pipeline behind `POST /v1/check`, for one person's devices.

```
POST /v1/check
Authorization: Bearer <access key>
{"paragraphs": ["Eu vou na praia amanha."], "locale": "pt-BR"}

200 {"paragraphs": [{"issues": [{"start": 16, "end": 22, "original": "amanha", "suggestion": "amanhã", "kind": "spelling", "reason": "..."}]}]}
```

- **Limits:** at most 20 paragraphs of 2000 characters and 64 KB per request. `locale` is `pt-BR` (the default) or `en`. Offsets count UTF-16 code units, the unit of JavaScript strings.
- **Errors:** `401 unauthorized`, `400 invalid_request`, `413 too_large`, `429 rate_limited`, `429 subscription_limit` (with `resets_at` when known), `503 billing_guard`, `502 check_failed`.
- **Health:** `GET /health` answers 200 without a key.
- **Memory:** with `DATA_DIR`, the server remembers sentences as [How Proofreader works](how-it-works.md#what-it-reads-and-sends) describes.
  - `POST /v1/forget` with `{"paragraph": "...", "locale": "pt-BR", "original": "amanha"}` forgets a sentence whose fix the person turned down and answers 204.
  - `GET /v1/stats` answers `{"days": 7, "memory": ..., "model": ...}`, the sentences of the last week answered from memory and by claude.

| Variable | Meaning |
|---|---|
| `PORT` | Port of the HTTP server |
| `ACCESS_KEY_FILE` | File with the bearer key, at least 32 characters |
| `CLAUDE_BINARY` | Path of the `claude` binary |
| `CLAUDE_MODEL` | `haiku` or `sonnet`. In the live test of [development.md](development.md), `sonnet` caught 40 of 40 known errors in every run and `haiku` 36 to 38, in about the same time; `haiku` spends less of the subscription |
| `CLAUDE_TOKEN_FILE` | File with the token printed by `claude setup-token` |
| `CLAUDE_HOME` | Writable directory used as home, config directory and working directory of `claude` |
| `CHECKS_PER_HOUR` | Checks accepted per hour |
| `WARM_PROCESSES` | `claude` processes kept started and waiting, from 0 to 4 |
| `DATA_DIR` | Optional writable directory for the memory database, `memory.db`. Without it the server remembers nothing |

In the extension button, choose *Server* and give the address and the key; the browser asks for access to that address.
