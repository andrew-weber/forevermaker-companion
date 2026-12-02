# ForeverMaker companion

This program runs on your computer. It signs you in to [forevermaker.xyz](https://forevermaker.xyz), remembers your World of Warcraft folder, and keeps quests in step with the website. Finished quests go up. Accepted quests come down into the game addon. It can also install the ForeverMaker addon into Classic and Forever. Closing the window leaves it running in the tray.

The source in this repository is the program the website offers for download.

## Download

The website's **Download companion** menu uses these files from the [latest release](https://github.com/andrew-weber/forevermaker-companion/releases/latest):

- [Windows](https://github.com/andrew-weber/forevermaker-companion/releases/latest/download/forevermaker-desktop-windows-amd64.zip) — `forevermaker-desktop-windows-amd64.zip`
- [Linux](https://github.com/andrew-weber/forevermaker-companion/releases/latest/download/forevermaker-desktop-linux-amd64.zip) — `forevermaker-desktop-linux-amd64.zip`

The Mac window is paused. The last published one is [v0.1.2](https://github.com/andrew-weber/forevermaker-companion/releases/download/v0.1.2/forevermaker-desktop-darwin-arm64.zip). `scripts/build-desktop-darwin.sh` still builds it on a Mac.

Each release also includes `SHA256SUMS`. Compare that list with the file you downloaded to check it was not changed on the way.

### Windows

Unzip it and double-click `ForeverMaker.exe`. The window has no separate console. Windows may say the file is unrecognized, because it is not signed by Microsoft.

The same release also includes the bare program `forevermaker-desktop-windows-amd64.exe`. The window's update button replaces the running file with that program.

### Mac

The app is not notarized, so macOS asks you to confirm the first time it opens. The app does not appear in the Dock. This zip is built for Apple silicon. An Intel Mac can use the command-line file `forevermaker-darwin-amd64` from the same release. New releases do not include a Mac window while that build is paused.

### Linux

Unzip it. Inside is `ForeverMaker`, already marked executable. Double-click that file. The window uses the system's OpenGL and X11 libraries, so those need to be installed.

The same release also includes the bare program `forevermaker-desktop-linux-amd64`. The window's update button replaces the running file with that program. A download from the browser is not marked executable, which is why the zip is the file to open.

## Use the window

1. **Sign in.** The website opens. Approve this computer there. Your password stays on the website. The signed-in name opens that account's public profile.
2. **Choose folder.** Pick the World of Warcraft install, the folder that contains `_classic_era_` or `_forever_`. Choosing either of those game folders is refused. On Linux this uses the desktop's folder chooser.
3. **Sync Live** keeps watching that folder. It uploads a character file when the file changes, and it writes accepted quests into the addon about every two seconds. In game, `/reload` loads those quests. The button then says **Stop Live Sync**. The other controls stay off while that loop runs. The choice is saved.
4. **Sync now** does that upload and download once, while live sync is off. After a sync, the window says `Last synced at` and the clock time. A computer that has never synced says `Not synced.`
5. **Start when I sign in** opens this window the next time you sign in to the computer.
6. Closing the window leaves ForeverMaker in the tray. Open it again from the tray icon.

Sign in and a game folder are both required before sync runs.

### Addons

Classic and Forever each have a pod. Green means ForeverMaker is current, yellow means an update is ready, red means it is not installed, and blue-gray means that game was not detected. **Install the add-on** and **Update the add-on** copy the public GitHub `main` branch into that game's `Interface/AddOns/ForeverMaker`, and leave `InboxData.lua` in place.

Five clicks on "Closing this window leaves ForeverMaker in the tray." open the saved website address. The clicks have to come within two seconds of each other, and live sync has to be off. That address is how a developer points this window at another site. The default is `https://forevermaker.xyz`.

The session and the saved folder live in:

- Windows: `%AppData%\forevermaker`
- Mac: `~/Library/Application Support/forevermaker`
- Linux: `~/.config/forevermaker`

**Sign out** deletes the session file on this computer.

## Command line

The same release includes `forevermaker` for the terminal: `forevermaker-windows-amd64.exe`, `forevermaker-windows-arm64.exe`, `forevermaker-darwin-arm64`, `forevermaker-darwin-amd64`, `forevermaker-linux-amd64`, and `forevermaker-linux-arm64`.

```sh
forevermaker setup --wow ~/Games/wow
forevermaker login
forevermaker whoami
forevermaker upload
forevermaker download
forevermaker watch
forevermaker logout
forevermaker update
```

`login` opens the website and waits for approval. `whoami` prints `You are authenticated.` when the website accepts the saved session.

`setup` saves the World of Warcraft folder. `--url` defaults to `https://forevermaker.xyz`. `--origin` or `FOREVERMAKER_ORIGIN` overrides the website for one run. Plain HTTP is allowed only for localhost.

`upload` sends each character's saved quest file. A file whose bytes were already accepted is skipped. The record is hashes in `uploads.json`, beside the session.

`download` writes accepted quests into the addon's `InboxData.lua`. `/reload` loads that file.

`watch` is the same loop as **Sync Live**. Press R in that terminal to check again. Ctrl+C stops it.

`forevermaker update` downloads the latest release for this computer, checks it against `SHA256SUMS`, and replaces the command-line program you ran.

The desktop window checks the companion release and the addon version when it opens, then again every 30 seconds. When a newer window is published, **Update to** that version downloads it, checks `SHA256SUMS`, and replaces the window you are running. Quit and open ForeverMaker again to use it. A newer addon shows **Update the add-on**. The website's Download companion links always use the latest release, so a new release is what both the site and the window offer.

`forevermaker --version` prints the release tag, such as `v0.1.2`. A build from source prints `dev`.

## Build from source

The module asks for Go 1.26.

```sh
go test ./...
go run ./cmd/forevermaker-desktop
```

A merge to `main` tags the next patch version and attaches the desktop and command-line files to a GitHub Release. Pull requests run tests only. The Mac window is not part of that release while its job is paused. The workflow is `.github/workflows/release.yml`.
