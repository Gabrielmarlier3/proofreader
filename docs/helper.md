# The helper on Windows and Linux

macOS is not supported yet.

1. **The tool of your AI**, signed in with your account: Claude Code (Pro or Max, https://code.claude.com/docs/en/setup, `claude` then `/login`), Codex for ChatGPT (`npm i -g @openai/codex`, then `codex login`) or the Antigravity CLI for Google (https://antigravity.google/docs/install/, then `agy`).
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

The installer finds each tool by itself, because a browser does not see the PATH of your terminal, and records where each one is in `config.json`; it needs at least one. A look-alike such as an editor's `copilot` shim is skipped, since it checks what each tool's `--version` prints. When Claude Code keeps its login in a folder other than `~/.claude`, pass it with `--claude-config-dir`, or run the installer where `CLAUDE_CONFIG_DIR` is set. It registers the helper for Chrome, Chromium, Brave, Edge and Vivaldi:
- **Linux:** one manifest in the folder of each browser you have run, `~/.config/<browser>/NativeMessagingHosts`.
- **Windows:** one key, `HKCU\Software\Google\Chrome\NativeMessagingHosts`, which all of them read.

| Command | What it does |
|---|---|
| `proofreader install [--claude PATH] [--claude-config-dir DIR] [--quiet]` | Installs for this user and registers the helper; on Windows, opening the exe does the same |
| `proofreader status` | Shows where the helper is, which browsers know it and which Claude login it uses |
| `proofreader uninstall [--quiet]` | Removes everything install wrote; on Windows also from *Installed apps* |
| `proofreader serve` | Runs the HTTP server, configured by environment variables (see [server.md](server.md)) |
| `proofreader version` | Prints the version |
