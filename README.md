# ForeverMaker companion

A command-line program that signs this computer in and moves ForeverMaker quests between the game and the website. A desktop window signs in and saves the World of Warcraft folder. Sync Live runs the same loop as `forevermaker watch`, and that choice is saved. While it runs, the button says Stop Live Sync and the other controls are disabled. Sync now, while the loop is off, uploads character files and writes accepted quests once. Closing the window leaves that loop in the tray. Start when I sign in opens the window at the next sign-in. Under Sync, Classic and Forever sit side by side. Green means ForeverMaker is current, yellow means an update is ready, red means it is not installed, and blue-gray means that game was not detected. Install the add-on and Update the add-on copy the public GitHub `main` branch into that game's `Interface/AddOns`, and leave `InboxData.lua` in place.

```sh
go run ./cmd/forevermaker-desktop
```

```sh
go test ./...
go run ./cmd/forevermaker setup --wow ~/Games/wow
go run ./cmd/forevermaker login
go run ./cmd/forevermaker whoami
go run ./cmd/forevermaker upload
go run ./cmd/forevermaker download
go run ./cmd/forevermaker watch
go run ./cmd/forevermaker logout
```

`login` opens the website and waits for approval. `whoami` prints `You are authenticated.` when the website accepts the saved session. The session is stored in the user config directory, in `forevermaker/session.json`.

`setup` saves the World of Warcraft folder and the website in `config` beside the session. The folder is the install, the one that contains `_classic_era_` or `_forever_`. Choosing either game folder is refused. That directory is `%AppData%\forevermaker` on Windows, `~/Library/Application Support/forevermaker` on Mac, and `~/.config/forevermaker` on Linux. `--url` defaults to `https://forevermaker.xyz`. Later commands use that file. `--origin` or `FOREVERMAKER_ORIGIN` overrides the website for one run. Plain HTTP is allowed only for localhost.

`upload` skips a character file whose bytes were already accepted for this sign-in and website. A changed file is sent again. The record is `uploads.json` beside the session, and it stores hashes rather than the session itself.

`download` reads the quests this account accepted on the website and writes them into the addon's `InboxData.lua`. A `/reload` loads that file into the quest log.

`watch` keeps looking at that folder and uploads a character file when its bytes change. It also writes accepted quests into the addon when it starts, about every two seconds, and when R is pressed in that terminal. An upload problem is reported and does not stop those checks. A `/reload` loads the new file. Stop it with Ctrl+C.

`forevermaker --version` prints `dev` for a local build. A GitHub release build prints the tag, such as `v0.1.0`.

`forevermaker update` downloads the latest public release for this computer, checks it against `SHA256SUMS`, and replaces the program you ran. A build that is already current is left in place. A local `dev` build is replaced by the release. This works once the repository is public.

## Releases

A merge to `main` tags the next patch version and builds the companion. The first release is `v0.1.0`. The one after `v0.1.0` is `v0.1.1`. The workflow tests, then cross-compiles one command-line file for Linux, Mac, and Windows (`amd64` and `arm64`). It also builds `forevermaker-desktop-windows-amd64.exe`, the window, with no console, `forevermaker-desktop-linux-amd64`, and `forevermaker-desktop-darwin-<arch>.zip`, which contains `ForeverMaker.app`. The Linux window uses the system OpenGL and X11 libraries. The Mac file is built on a Mac for that machine's architecture. It attaches those files and `SHA256SUMS` to a GitHub Release, and the release creates the tag. `forevermaker update` replaces the command-line file for that computer.

The repository stays private, so those files are only available to people who can read it. The same release becomes a public download when the repository is made public. No second build is required.

Pushing a tag shaped like `v1.2.3` yourself still builds that exact version. Pull requests run tests only. The workflow is `.github/workflows/release.yml`.
