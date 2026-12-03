# The `agy` contract

What `server/internal/antigravity` relies on, checked against the Antigravity CLI 1.1.27, December 2026. The captured run is `testdata/antigravity-check.jsonl`.

```
agy -p "" --input-format stream-json --output-format stream-json --json-schema <schema> --disable-slash-commands --effort low [--model <m>]
```

| Behavior | How it was checked |
|---|---|
| With `--input-format stream-json`, agy waits for `{"event":"user","message":{"content":…}}` lines on stdin and runs a turn for each; closing stdin ends the run. The schema applies to the final result. | A live run, captured. |
| The output is `init`, `step_update` and `result` events. An answer takes only the steps `user_input`, `agent_response` and `finish`. `result` carries `status` (`SUCCESS` on success) and `structured_output`. | The captured run. |
| agy reads its settings and keeps its conversations under `HOME`, while the sign-in stays in the system keyring: a run with `HOME` set to an empty folder holding only Proofreader's settings is still signed in. | Live runs with another `HOME`. |
| `init` lists every tool of the agent, 57 of them, whatever the deny rules of the settings or the `tools: []` of a custom agent say; a custom agent picked with `--agent` also lost the structured output and took four turns. So a run is refused when it takes any step other than answering. | Live runs. |
| There is no flag for a system prompt, so Proofreader's instructions go before the text in the user turn. | `agy --help`. |
| `--mode plan` has no effect together with `--disable-slash-commands`. | Its warning on a live run. |
| Nothing in the output says how a run was paid; `init` names the model only when `--model` is given. | The captured run. |
| On the account tested, whose plan lists only Claude models, the default model caught 40 of the 40 known errors, about 8 s a check and about 23,000 input tokens each. | `go test -tags live ./internal/runner/` with `LIVE_AI_BACKEND=antigravity`. |
