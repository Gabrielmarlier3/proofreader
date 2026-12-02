# Proofreader

Grammar checking in the browser, in the spirit of LanguageTool: while you type on any site, the paragraphs you changed go to Claude Haiku, and the errors come back underlined, each with a suggestion and a short reason. It runs on **your own Claude subscription** through the official Claude Code, never on a paid API key.

It checks Brazilian Portuguese and English. The extension speaks English or Portuguese, after the browser's language, and the reasons come in that language too.

An Android app checks the same way on phones, through a server of your own.

Proofreader is an independent project, not made or endorsed by Anthropic.

## How it reaches Claude

A browser extension cannot use a Claude subscription by itself: the subscription login only works inside Claude Code. So Proofreader has two parts:

- **The extension** (`extension/`) reads the fields you type in and draws the underlines, the card of one issue and the list of all of them.
- **The Android app** (`android/`) underlines as the system spell checker and fixes selected text, through a server of your own.
- **The helper** (`server/`, one Go binary) runs the official `claude -p` with Haiku and answers the extension. It runs in one of two ways:
  - **On this computer** (the default): the browser starts the helper through native messaging, and the helper uses the Claude Code login you already have. Nothing listens on the network.
  - **On a server of your own**: `proofreader serve` answers HTTPS requests that carry an access key, for all your devices.

```
field → content script → service worker → native messaging (or HTTPS) → helper → claude -p (Haiku, no tools, JSON Schema)
```

## Install on Windows or Linux

macOS is not supported yet.

1. **Claude Code**, signed in with your Claude account (Pro or Max). Install it from https://code.claude.com/docs/en/setup, run `claude` once and sign in.
2. **The helper**, from the [latest release](https://github.com/Gabrielmarlier3/proofreader/releases/latest):
   - **Windows:** download [`proofreader-windows-amd64.exe`](https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/proofreader-windows-amd64.exe) (or [`-arm64.exe`](https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/proofreader-windows-arm64.exe)) and open it. It installs for your user only, in `%LOCALAPPDATA%\Programs\Proofreader`, and waits for Enter before closing. The binary is not signed yet:
     - SmartScreen shows "Windows protected your PC": choose *More info*, then *Run anyway*;
     - with Smart App Control turned on, Windows 11 blocks unsigned programs and offers no way around it.
   - **Linux:** run

     ```
     curl -fsSL https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/install.sh | sh
     ```

     It downloads the build for your processor, checks it against `SHA256SUMS` and runs `proofreader install`; add `-s -- --claude-config-dir DIR` after `sh` to pass options. Or download [`proofreader-linux-amd64.tar.gz`](https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/proofreader-linux-amd64.tar.gz) (or [`-arm64`](https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/proofreader-linux-arm64.tar.gz)), extract it and run `./proofreader install`. It puts the binary in `~/.local/bin`.
     - Browsers installed as Flatpak or Snap cannot start a native helper, and the installer names the ones it finds. The Chromium that Ubuntu installs by default is a Snap.
3. **The extension:**
   1. download and extract [`proofreader-extension.zip`](https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/proofreader-extension.zip);
   2. open the extensions page of the browser (`chrome://extensions`, `brave://extensions`, `edge://extensions`) and turn on developer mode;
   3. choose *Load unpacked* and pick the extracted folder.

   Reload the tabs that were already open. The extension button tells whether the helper is ready, and offers the download when it is missing.

The installer finds Claude Code by itself, because a browser does not see the PATH of your terminal. When Claude Code keeps its login in a folder other than `~/.claude`, pass it with `--claude-config-dir`, or run the installer where `CLAUDE_CONFIG_DIR` is set. It registers the helper for Chrome, Chromium, Brave, Edge and Vivaldi:
- **Linux:** one manifest in the folder of each browser you have run, `~/.config/<browser>/NativeMessagingHosts`.
- **Windows:** one key, `HKCU\Software\Google\Chrome\NativeMessagingHosts`, which all of them read.

| Command | What it does |
|---|---|
| `proofreader install [--claude PATH] [--claude-config-dir DIR] [--quiet]` | Installs for this user and registers the helper; on Windows, opening the exe does the same |
| `proofreader status` | Shows where the helper is, which browsers know it and which Claude login it uses |
| `proofreader uninstall [--quiet]` | Removes everything install wrote; on Windows also from *Installed apps* |
| `proofreader serve` | Runs the HTTP server, configured by environment variables (below) |
| `proofreader version` | Prints the version |

## Using it

- **Underlines:** red for spelling, amber for grammar, teal for punctuation. With the caret on one, a card shows the suggestion and its reason.
- **The list:** the badge at the corner of the field, or `Alt+Shift+K`, opens every correction of the field beside it.
  - *Apply all* and *Ignore all*, or only one kind after picking its filter, each with an undo;
  - the arrows pick a row, `Enter` applies it, `Delete` ignores it and `Ctrl+Enter` applies all;
  - *Always ignore* puts a word in your dictionary, so it is not underlined on any site.
- **Fixing spelling on its own:** off until you turn on *Fix spelling on its own* in the extension button. Spelling fixes (accents and misspelled words) then go into the text as soon as they come back, and grammar and punctuation stay underlined for you to decide.
  - A fixed word gets a dashed green underline. Hovering it, or putting the caret on it, opens a card with the old word: *Undo* puts it back and is taken as a turned-down fix, so the field leaves it alone and the server forgets the sentence; *Keep* removes the mark.
  - It waits for a short pause in your typing, never touches the word at the caret or text the field already had when you first clicked in it, and keeps the caret where it was. The field's own `Ctrl+Z` undoes a fix too, and that fix is not made again in the field.
- **The extension button:** turns checking on or off, everywhere or on the current site, and chooses between the helper of this computer and a server of your own.
- **Advanced settings:** the shortcut, the pause before the sentence being typed is sent, the words of the dictionary and the sites turned off.

## What it reads and sends

- **Fields it reads:** textareas, text inputs and editable areas such as the editors of Gmail, Slack or WhatsApp Web.
  - It never reads password, e-mail, number, phone, URL, card or one-time-code fields, read-only fields or code editors (CodeMirror, Monaco, Ace).
  - Google Docs draws its text on a canvas and is not supported.
- **When it sends:** text is checked sentence by sentence.
  - A sentence that ends in a period, question mark or exclamation mark goes as soon as it ends, while you write the next one;
  - the sentence you are still typing waits for a pause, one second unless you change it in the advanced settings;
  - only sentences that changed are sent, two per request, nearest the cursor first, and up to three requests at a time; the ones already checked are remembered until the browser closes, in memory, never on disk. A long pasted text gets underlined bit by bit.
- **Where the text goes:** to Anthropic, through your Claude Code, like any prompt you type there. You can turn checking off everywhere or on one site from the extension button.
- **What the helper remembers:** a sentence it already checked is answered at once, without claude.
  - It keeps, in an SQLite database, the fixes found for each sentence under a SHA-256 fingerprint of the sentence, never the sentence itself. The fixes do hold the wrong words and their suggestions.
  - A first answer is provisional: the next time the sentence comes, claude is asked again in the background, and only two agreeing answers confirm it.
  - A sentence unused for 90 days is forgotten, and every use renews it.
  - Words that exist in no language you write and have one correction, such as "amanha", join a list once claude marks them so in three different sentences, and are blocked for good if it ever fixes them otherwise. A sentence is also looked up with those words fixed, so "Vou amanha cedo." is answered at once when "Vou amanhã cedo." was checked before.
  - *Ignore* on a fix makes the helper forget that sentence and keep the word out of the list.

## Your subscription, and its limits

- **Billing guards:**
  - claude gets the environment of your session minus every variable that would sign in or bill another way (`ANTHROPIC_*`, `CLAUDE_CODE_OAUTH_TOKEN`, `CLAUDE_CODE_USE_*`);
  - it runs in safe and restricted mode, so your plugins, hooks and CLAUDE.md files never take part;
  - every check verifies on claude's own stream that it ran on the subscription with Haiku and was not billed beyond the plan. Otherwise checking stops until the helper restarts.
- **Usage:** checks count against the same usage limits as your own Claude Code sessions. Haiku is the lightest model, and the helper caps checks at 300 per hour.
- **Terms:**
  - Anthropic's terms let a person sign in to the unmodified Claude Code with their own subscription, and say that `claude -p` usage draws from the subscription limits;
  - they also forbid third parties from routing requests through Free, Pro or Max credentials on behalf of their users;
  - Proofreader never touches your credentials: it only runs the Claude Code you installed, signed in with your account, for you. Whether that fits ordinary individual use is your call;
  - read https://code.claude.com/docs/en/legal-and-compliance before you rely on it.

## Your own server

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
- **Memory:** with `DATA_DIR`, the server remembers sentences as described above.
  - `POST /v1/forget` with `{"paragraph": "...", "locale": "pt-BR", "original": "amanha"}` forgets a sentence whose fix the person turned down and answers 204.
  - `GET /v1/stats` answers `{"days": 7, "memory": ..., "model": ...}`, the sentences of the last week answered from memory and by claude.

| Variable | Meaning |
|---|---|
| `PORT` | Port of the HTTP server |
| `ACCESS_KEY_FILE` | File with the bearer key, at least 32 characters |
| `CLAUDE_BINARY` | Path of the `claude` binary |
| `CLAUDE_MODEL` | `haiku` or `sonnet`. In the live test below, `sonnet` caught 40 of 40 known errors in every run and `haiku` 36 to 38, in about the same time; `haiku` spends less of the subscription |
| `CLAUDE_TOKEN_FILE` | File with the token printed by `claude setup-token` |
| `CLAUDE_HOME` | Writable directory used as home, config directory and working directory of `claude` |
| `CHECKS_PER_HOUR` | Checks accepted per hour |
| `WARM_PROCESSES` | `claude` processes kept started and waiting, from 0 to 4 |
| `DATA_DIR` | Optional writable directory for the memory database, `memory.db`. Without it the server remembers nothing |

In the extension button, choose *Server* and give the address and the key; the browser asks for access to that address.

## Android

A phone cannot run Claude Code, so the app in `android/` checks through a server of your own (`proofreader serve`, above), reached over your network or a VPN such as Tailscale. It runs from Android 10.

- **Underlines as you type:** the app is a system spell checker.
  - In apps that ask Android for one, such as Chrome and most text fields, errors are underlined and the fix is one tap away;
  - a sentence is underlined once you start the next one, because Android sends nothing after the last word;
  - apps with an editor of their own, such as Samsung Notes, do not ask.
- **The bubble:** next to the field you type in, in any app, a bubble shows how many errors there are, and the errors are underlined, as the extension does in the browser.
  - The underlines come from the bubble's own check of each whole sentence, and a sentence is checked again whenever it changes. The system spell checker cannot do that alone: Android does not ask it again when a word in the middle of a sentence is replaced. Where the bubble draws, the system spell checker steps aside, so underlines are not doubled.
  - Tapping it opens a panel with one error at a time, selected in the field: *Apply* fixes it and moves to the next, *Ignore* skips it, and *Fix all* takes care of the rest.
  - It is an accessibility service, turned on in Android's accessibility settings. It reads only the field being typed in, never a password, and keeps no text. It shares the spell checker's memory, so it asks the server nothing for sentences already checked.
  - A fix replaces the field's text, so the field's own undo forgets what came before it.
- **A whole passage:** select it and choose *Proofreader* in the text menu. A sheet lists every correction with its reason, and *Apply all* gives the app the fixed text. It is copied too, since some apps, Chrome among them, drop the selection it would replace: then paste it over.
- **What it sends:** each finished sentence once, waiting on the server only for those; the sentence being typed goes after a pause. Taking a suggestion asks nothing more, and checked sentences stay in memory only.

There is no store release yet. To install on your own phone from a computer with the Android SDK:

```
cd android
./gradlew assembleRelease
adb install app/build/outputs/apk/release/app-release.apk
adb shell pm grant dev.marliere.proofreader android.permission.WRITE_SECURE_SETTINGS
```

- **The release build** is signed with the computer's Android debug key, which is enough for a phone of your own.
- **Setup:** open the app, give the server's address and access key, use *Test*, then *Use Proofreader*. Samsung hides the choice of spell checker, so the app makes it with the permission granted above.
  - *Allow in the background* lets it check while other apps are on screen, since Android may otherwise put it to sleep or keep it off the network.
  - The *How it is working* card says when Android last asked for a check and how the server answered, or why it failed. It keeps no text.
  - *Open Accessibility* leads to the bubble's switch, under *Installed apps* (or *Installed services* on older Samsung phones). Android 13 and later may gray it out for an app installed by adb: open the app's info, tap ⋮, *Allow restricted settings*, and try again. `adb shell appops set dev.marliere.proofreader ACCESS_RESTRICTED_SETTINGS allow` does the same from the computer.
- **After reinstalling or updating the app, restart the phone.** Android keeps a dead connection to a spell checker that was replaced, seen on Android 10 and 17, and nothing gets underlined until the restart.
- **Force-stopping the app turns the bubble off.** Android drops a stopped app from its accessibility services; turn it on again in the settings. An update with `adb install -r` keeps it on.

## Development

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

## Next

- Signing the Windows binary, through the free open source program of SignPath Foundation.
- The Chrome Web Store and winget.
- macOS.
- Android: a signed APK in the releases, and a store.

## Releases

A tag `v<version>` matching `VERSION` makes the release workflow run the tests, build the assets with `make dist` and publish them with the notes in `docs/releases/<version>.md`.

## License

MIT. See `LICENSE`.
