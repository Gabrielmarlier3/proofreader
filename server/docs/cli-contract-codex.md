# The `codex app-server` contract

What `server/internal/codex` relies on, checked against codex-cli 0.166.0 on a ChatGPT Free account, December 2026. The captured session is `testdata/codex-check.json`.

```
codex app-server -c forced_login_method="chatgpt" -c project_doc_max_bytes=0 -c web_search="disabled" -c otel.metrics_exporter="none" --disable <feature>…
```

| Behavior | How it was checked |
|---|---|
| The app-server speaks newline-delimited JSON-RPC on stdin and stdout, without a `jsonrpc` field: `initialize`, then the `initialized` notification. | A live session, captured. |
| `account/read` answers `{"account": {"type": "chatgpt", "planType": …}}` on a ChatGPT sign-in, and `type: "apiKey"` on an API key. | The live session, and `generate-json-schema`. |
| `thread/start` takes `ephemeral`, `baseInstructions`, `model`, `approvalPolicy`, `sandbox` and `cwd`, and answers the `model`, `modelProvider` and `instructionSources` it used. With `project_doc_max_bytes=0` and an empty working directory, `instructionSources` is empty. | The live session. |
| Without `model`, a thread takes the person's default model, which a Free plan cannot use: the turn fails. So the model is always given. | A live run without it. |
| `turn/start` takes `outputSchema` and `effort`. The final `agentMessage` of the turn is the JSON of the schema, and `turn/completed` carries `status` and, on failure, an `error` with `codexErrorInfo` (`usageLimitExceeded`, `rateLimitExceeded`, `unauthorized`, …). | The live session and the generated schema. |
| `account/rateLimits/updated` and `account/rateLimits/read` give the `usedPercent` and `resetsAt` of each plan window and whether the account has purchased credits. | The live session. |
| Every feature that gives the model a tool is on by default (`shell_tool`, `unified_exec`, `browser_use`, `computer_use`, `apps`, `plugins`, `image_generation`, …); `--disable` turns each one off. Turning them off took a check from about 8,300 to 5,900 input tokens. | `codex features list`, and two live runs. |
| `gpt-6-luna` at `low` effort caught 37 of the 40 known errors of the live test; at `medium`, 39 in two runs, about 4 s a check. | `go test -tags live ./internal/runner/` with `LIVE_AI_BACKEND=codex`. |
| `codex login status` writes `Logged in using ChatGPT`, `API key configured` or `Not logged in`. | A live run. |
