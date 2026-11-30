# What this service relies on from `claude -p`

Checked on Claude Code 2.1.332. When the command line is updated, run the live test and read this file again.

The command, from `internal/agent/agent.go`:

```
claude -p --input-format stream-json --output-format stream-json --verbose
  --model <haiku|sonnet> --effort low --tools ""
  --permission-mode dontAsk --permission-prompts none --restricted --safe-mode
  --strict-mcp-config --disable-slash-commands --no-session-persistence
  --json-schema <prompts/edits.schema.json> --system-prompt <prompts/proofread.md>
```

## One process, one check

| Point | How it was checked |
|---|---|
| With `--tools ""` and `--json-schema`, `init` lists only `StructuredOutput` in `tools`, and `mcp_servers` is empty. | Captured stream, kept trimmed in `testdata/claude-check-one.jsonl`. |
| The model answers by calling `StructuredOutput`, then the turn ends with one `type: "result"` line whose `structured_output` holds the object that matches the schema. `result` holds the same object as a string. `num_turns` is 2. | Same capture, and `testdata/claude-check-batch.jsonl` with six paragraphs. |
| With a subscription login, `apiKeySource` is `none` and `model` is `claude-haiku-5-5`. | Same captures. |
| With `ANTHROPIC_API_KEY` in the environment, `apiKeySource` is `ANTHROPIC_API_KEY`. | Capture made for alexa-bridge on 2.1.329, kept in `testdata/claude-api-key.jsonl`. |
| Nothing is printed before the first message, so a process can be started ahead of time and wait on stdin. | Process left waiting for 8 seconds before the message. |
| Haiku thinks even with `--effort low` (about 250 thinking tokens for one paragraph). Without thinking it missed errors in English paragraphs, so thinking stays on. | Runs with and without `MAX_THINKING_TOKENS=0`. |
| The prompt alone did not stop Haiku from flagging chat abbreviations or from writing reasons in English. The descriptions in the schema fixed both for mixed paragraphs; a paragraph only in English still got reasons in English until the last line of the prompt said who reads them. | Runs of the same six paragraphs before and after the descriptions, and of three English paragraphs before and after the last line. |
| With `reason_language` in the message, named in the schema description and in the last line of the prompt, reasons follow it whatever the language of the paragraph: English reasons for Portuguese text and Portuguese reasons for English text. | Live test with both crossings. |
| `--bare` cannot be used: it never reads an OAuth token. | `claude --help`. |
| `--safe-mode` works in print mode with a subscription login: `init` still reports `apiKeySource: none` and the model asked for, and only built-in plugins remain. | Live run on 2.1.332. |
| `claude auth status --json` prints `loggedIn`, `authMethod` (`claude.ai` for a subscription, `none` signed out), `configDirectory` and `subscriptionType`, exits 1 when signed out, and spends no usage. | Run signed in and with an empty config directory, kept trimmed in `testdata/claude-auth-status-*.json`. |
| Closing stdin ends the process with exit code 0. | Every probe run. |

`rate_limit_event`, `isUsingOverage` and the usage limit are read the same way as in alexa-bridge, whose `docs/cli-contract.md` records what was and was not observed.

## Times and memory

| Where | Measure |
|---|---|
| Development machine, x86-64 | Memory of a process waiting for its message: about 188 MB. One paragraph on a waiting process: 1.5 to 2.3 s. Six paragraphs with ten errors: about 6 s. |
| Production host, ARM64, hardened container with 1 CPU | Memory of the container with one process waiting: about 120 MiB. One paragraph through the service: 1.6 to 2.9 s. |
