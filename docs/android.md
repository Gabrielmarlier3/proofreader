# Android

A phone cannot run Claude Code, so the app in `android/` checks through a server of your own ([`proofreader serve`](server.md)), reached over your network or a VPN such as Tailscale. It runs from Android 10.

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

There is no store release yet. Download [`proofreader-android.apk`](https://github.com/Gabrielmarlier3/proofreader/releases/latest/download/proofreader-android.apk) from the latest release, or build and install it from a computer with the Android SDK:

```
cd android
./gradlew assembleRelease
adb install app/build/outputs/apk/release/app-release.apk
adb shell pm grant dev.marliere.proofreader android.permission.WRITE_SECURE_SETTINGS
```

- **Signing:** the APK in the releases is signed with Proofreader's own key. A build from source is signed with the computer's Android debug key, unless `~/.config/proofreader/android-release.properties` (or the file named by `PROOFREADER_ANDROID_SIGNING`) gives a keystore with `storeFile`, `storePassword`, `keyAlias` and `keyPassword`. Android refuses an update signed with another key, so moving between the two takes an uninstall.
- **Setup:** open the app, give the server's address and access key, use *Test*, then *Use Proofreader*. Samsung hides the choice of spell checker, so the app makes it with the permission granted above.
  - *Allow in the background* lets it check while other apps are on screen, since Android may otherwise put it to sleep or keep it off the network.
  - The *How it is working* card says when Android last asked for a check and how the server answered, or why it failed. It keeps no text.
  - *Open Accessibility* leads to the bubble's switch, under *Installed apps* (or *Installed services* on older Samsung phones). Android 13 and later may gray it out for an app installed by adb: open the app's info, tap ⋮, *Allow restricted settings*, and try again. `adb shell appops set dev.marliere.proofreader ACCESS_RESTRICTED_SETTINGS allow` does the same from the computer.
- **After reinstalling or updating the app, restart the phone.** Android keeps a dead connection to a spell checker that was replaced, seen on Android 10 and 17, and nothing gets underlined until the restart.
- **Force-stopping the app turns the bubble off.** Android drops a stopped app from its accessibility services; turn it on again in the settings. An update with `adb install -r` keeps it on.
