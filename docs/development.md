# Development

```
make dist                   release assets in dist/release for the version in VERSION, with SHA256SUMS

cd server
make vet test               no network, no real claude
make build                  binary for this machine

cd extension
npm ci --maxsockets 4
npm test
npm run typecheck
npm run build               dist/, loaded unpacked

cd android
./gradlew test assembleDebug  unit tests and the debug APK
```

- **Version:** `VERSION` at the root is the only place it is written. The binaries, the extension manifest and the release file names all read it.
- **Half of the machine:** builds and tests never use more than that.
- **Live tests:** they start real `claude` processes and spend a little of the subscription, with `LIVE_CLAUDE_BINARY`, `LIVE_CLAUDE_MODEL`, `LIVE_CLAUDE_HOME` and either `LIVE_CLAUDE_TOKEN_FILE` or `LIVE_CLAUDE_CONFIG_DIR`, in `server/`.
  - `go test -tags live ./internal/agent/` checks one process at a time and reports its times and memory.
  - `go test -tags live ./internal/runner/` checks 36 sentences with 40 known errors through the whole service, in pairs as the clients send them. It fails below 95% or on any edit to a correct sentence; run it after changing the prompt, the schema, the input or the model. It needs `LIVE_CLAUDE_CONFIG_DIR`.
- **Android debug build:** it also reaches `http://127.0.0.1`, for a test server through `adb reverse`, and has a plain text field (`TestFieldActivity`) for trying the spell checker on a device.
- **Extension ID:** the manifest's `key` pins it to `eienmdepmcdainljclahkdmdlabghgim`, the ID the helper allows. `PROOFREADER_HOST_PERMISSIONS` grants a build access to a self-hosted server at install time.

`server/docs/cli-contract.md` records the `claude -p` behavior the helper depends on and how each point was checked.

## Releases

A tag `v<version>` matching `VERSION` makes the release workflow run the tests, build the assets with `make dist` and publish them with the notes in `docs/releases/<version>.md`.

## Next

- Signing the Windows binary, through the free open source program of SignPath Foundation.
- The Chrome Web Store and winget.
- macOS.
- Android: a store.
