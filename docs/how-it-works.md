# How Proofreader works

## How it reaches Claude

A browser extension cannot use a Claude subscription by itself: the subscription login only works inside Claude Code. So Proofreader has two parts:

- **The extension** (`extension/`) reads the fields you type in and draws the underlines, the card of one issue and the list of all of them.
- **The Android app** (`android/`) underlines as the system spell checker and fixes selected text, through a server of your own.
- **The helper** (`server/`, one Go binary) runs the official `claude -p` and answers the extension: with Haiku on your computer, and with Haiku or Sonnet on a server, as it is set up. It runs in one of two ways:
  - **On this computer** (the default): the browser starts the helper through native messaging, and the helper uses the Claude Code login you already have. Nothing listens on the network.
  - **On a server of your own**: `proofreader serve` answers HTTPS requests that carry an access key, for all your devices.

```
field → content script → service worker → native messaging (or HTTPS) → helper → claude -p (Haiku or Sonnet, no tools, JSON Schema)
```

## Using the extension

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
  - every check verifies on claude's own stream that it ran on the subscription with the model it asked for and was not billed beyond the plan. Otherwise checking stops until the helper restarts.
- **Usage:** checks count against the same usage limits as your own Claude Code sessions. The helper on your computer uses Haiku, the lightest model, and caps checks at 300 per hour.
- **Terms:**
  - Anthropic's terms let a person sign in to the unmodified Claude Code with their own subscription, and say that `claude -p` usage draws from the subscription limits;
  - they also forbid third parties from routing requests through Free, Pro or Max credentials on behalf of their users;
  - Proofreader never touches your credentials: it only runs the Claude Code you installed, signed in with your account, for you. Whether that fits ordinary individual use is your call;
  - read https://code.claude.com/docs/en/legal-and-compliance before you rely on it.
