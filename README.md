# Quindim

**English** · [Português](README.pt-BR.md)

Quindim checks what you type in the browser and points out spelling, grammar and punctuation mistakes, each with a short reason. It runs on the AI plan you already pay for, through that company's own command-line tool, so there is no API key to pay for: Claude, ChatGPT, or Google's Antigravity (experimental). It works in English and Brazilian Portuguese.

<p align="center"><img src="docs/images/en/hero.png" width="784" alt="An e-mail being written, with mistakes underlined and a card suggesting “it's” in place of “its”"></p>

Red is spelling, amber is grammar, teal is punctuation. Click an underlined word to see the fix and why. Spelling can also be fixed for you while you type, and those words get a green dashed line.

The name comes from Quindim, the rhinoceros who guides the children through grammar in *Emília no País da Gramática* (Emília in the Land of Grammar), by Monteiro Lobato, published in 1934 and now in the public domain.

## What you need

- One of these, installed and signed in with your own account:

  | AI | Plan | Tool | Sign in |
  |---|---|---|---|
  | Claude | Pro or Max | [Claude Code](https://code.claude.com/docs/en/setup) | `claude`, then `/login` |
  | ChatGPT | Any, Free included | [Codex CLI](https://github.com/openai/codex): `npm i -g @openai/codex` | `codex login` |
  | Google (experimental) | A Google AI plan | [Antigravity CLI](https://antigravity.google/docs/install/) | `agy` |

- Windows or Linux. Mac isn't supported yet.
- Chrome, Edge, Brave or Vivaldi.

## Install it on your computer

Three parts: your AI's tool, a small helper program, and the extension.

### 1. Your AI's tool

Install the tool of your AI from the table above, open a terminal and sign in with your account. You can have more than one.

### 2. The helper

A browser extension can't use your AI plan by itself, so a small program on your computer does it for it. It finds every tool from the table that you have. Get it from the [latest release](https://github.com/Gabrielmarlier3/quindim/releases/latest):

- **Windows:** download [`quindim-windows-amd64.exe`](https://github.com/Gabrielmarlier3/quindim/releases/latest/download/quindim-windows-amd64.exe) and open it. The file isn't signed yet, so Windows may say it protected your PC: click *More info*, then *Run anyway*.
- **Linux:** paste this in a terminal:

  ```
  curl -fsSL https://github.com/Gabrielmarlier3/quindim/releases/latest/download/install.sh | sh
  ```

Browsers installed as Flatpak or Snap can't start the helper; the installer tells you if it finds one. [More about the helper](docs/helper.md).

### 3. The extension

It isn't in the Chrome Web Store yet, so you load it in developer mode. It takes a minute.

1. Download [`quindim-extension.zip`](https://github.com/Gabrielmarlier3/quindim/releases/latest/download/quindim-extension.zip) and unzip it somewhere it can stay. The browser loads the extension from that folder, so don't delete it afterwards.

   <img src="docs/images/release-extension.png" alt="The release page, with quindim-extension.zip highlighted in the list of files">

2. Open `chrome://extensions` in the address bar (`edge://extensions` on Edge, `brave://extensions` on Brave).
3. Turn on **Developer mode** (1), click **Load unpacked** (2) and choose the folder you unzipped, the one with `manifest.json` inside.

   <img src="docs/images/en/developer-mode.png" alt="The extensions page, with the Developer mode switch and the Load unpacked button numbered 1 and 2">

   Quindim shows up in the list:

   <img src="docs/images/en/loaded.png" width="448" alt="The Quindim card on the extensions page, turned on">

4. Click the puzzle piece next to the address bar and pin Quindim, so its button stays in sight.

   <img src="docs/images/en/pin.png" width="370" alt="The extensions menu, with the pin next to Quindim highlighted">

5. Click the Quindim button. When it says **Ready to check**, you're done. Reload the tabs you already had open.

   <img src="docs/images/en/popup-ready.png" width="460" alt="The Quindim button open, showing Ready to check">

If it says the helper is missing, go back to step 2. With more than one AI on the computer, pick the one that answers right there:

   <img src="docs/images/en/popup-ai.png" width="460" alt="The Quindim button with the AI list under This computer, set to Codex (ChatGPT)">

## Using it

- Write in any text field. A finished sentence is checked right away; the one you're still typing waits for a short pause.
- Click an underlined word to see the suggestion and the reason, then apply or ignore it.
- The badge in the corner of the field opens every correction at once, and so does `Alt+Shift+K`. Fix them one by one or all together.

  <img src="docs/images/en/list.png" width="640" alt="The list of corrections next to the e-mail, with filters by kind and an Apply all button">

- Want spelling fixed for you? Turn on **Fix spelling on its own** in the Quindim button. Accents and misspelled words go straight into the text and get a green dashed line. Hover one to see what changed, and **Undo** if you meant it that way. Grammar and punctuation still wait for you.

  <img src="docs/images/en/popup-auto-fix.png" width="460" alt="The Fix spelling on its own switch in the Quindim button">

  <img src="docs/images/en/autofix.png" width="784" alt="“Tomorrow's” fixed on its own, with a card offering Keep and Undo">

You can turn checking off for one site, or everywhere, from the same button.

## On your phone (Android)

The Android app shows a bubble with the number of mistakes next to the field you type in, in any app, and underlines them. Tap the bubble to go through them one at a time or fix them all.

<p align="center">
  <img src="docs/images/en/phone-bubble.png" width="360" align="top" alt="A message on the phone with mistakes underlined and a bubble showing 3">
  <img src="docs/images/en/phone-panel.png" width="360" align="top" alt="The bubble's panel showing one mistake, with Apply, Ignore and Fix all 3">
</p>

A phone can't run these tools, so the app needs **a server of your own** running `quindim serve`: a computer at home or a small cloud server, reached over your network or a VPN such as Tailscale. [Setting up the server](docs/server.md).

1. On the phone, download [`quindim-android.apk`](https://github.com/Gabrielmarlier3/quindim/releases/latest/download/quindim-android.apk) and open it. Android asks you to allow installs from the browser. If Play Protect warns about an unknown app, install it anyway.
2. Open Quindim, enter your server's address and access key, tap **Test** and then **Save**.

   <img src="docs/images/en/phone-settings.png" width="360" alt="The app's server settings, with an example address">

3. Tap **Allow in the background**, so it keeps checking while you use other apps.
4. Turn the bubble on: tap **Open Accessibility**, then Quindim under *Installed apps* (or *Installed services*), and switch it on. On Android 13 and later, if the switch is grayed out, open the app's info, tap ⋮, choose **Allow restricted settings** and try again.

   <img src="docs/images/en/phone-accessibility.png" width="360" alt="Android's accessibility page for Quindim, switched on">

5. Restart the phone once.

The app can also be the phone's spell checker and fix a selected passage from the text menu. [More about the Android app](docs/android.md).

## Questions

**Does it cost anything?** Nothing extra. It runs on your plan, like the AI's own tool does, and counts toward the same usage limits. Quindim refuses to run a check that would bill an API key or credits you bought.

**Which AI is best?** In our test of 40 known mistakes, Claude Sonnet and Google's Antigravity caught all 40, ChatGPT (Codex) 39 and Claude Haiku 36 to 38. Codex takes about 4 s per check, Antigravity about 8 s. GitHub Copilot is next; Perplexity has no way to use its subscription outside its own apps.

**What does it send?** The sentences you write in text fields, to the company of the AI you picked, through its tool on your computer. It never reads password, card, e-mail or number fields, and you can turn it off per site. [Details](docs/how-it-works.md#what-it-reads-and-sends).

**Does it keep my text?** No. To answer repeated sentences faster it keeps a fingerprint of each one and the fixes found, never the sentence itself.

**Is it made by Anthropic, OpenAI or Google?** No, it's an independent project.

**Google Docs?** Not supported: Docs draws its text in a way extensions can't read.

## More

- [How it works](docs/how-it-works.md)
- [The helper](docs/helper.md)
- [Running your own server](docs/server.md)
- [The Android app in detail](docs/android.md)
- [Building from source](docs/development.md)

MIT license, see [LICENSE](LICENSE).
