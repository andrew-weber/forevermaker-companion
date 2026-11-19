# ForeverMaker companion

A command-line program that signs this computer in and moves ForeverMaker quests between the game and the website.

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

`setup` saves the World of Warcraft folder and the website in `config` beside the session. That directory is `%AppData%\forevermaker` on Windows, `~/Library/Application Support/forevermaker` on Mac, and `~/.config/forevermaker` on Linux. `--url` defaults to `https://forevermaker.xyz`. Later commands use that file. `--origin` or `FOREVERMAKER_ORIGIN` overrides the website for one run. Plain HTTP is allowed only for localhost.

`upload` skips a character file whose bytes were already accepted for this sign-in and website. A changed file is sent again. The record is `uploads.json` beside the session, and it stores hashes rather than the session itself.

`download` reads the quests this account accepted on the website and writes them into the addon's `InboxData.lua`. A `/reload` loads that file into the quest log.

`watch` keeps looking at that folder and uploads a character file when its bytes change. It also writes accepted quests into the addon when it starts, every five minutes, and when R is pressed in that terminal. Stop it with Ctrl+C.

`forevermaker --version` prints `dev` for a local build. A GitHub release build prints the tag, such as `v0.1.0`.

`forevermaker update` downloads the latest public release for this computer, checks it against `SHA256SUMS`, and replaces the program you ran. A build that is already current is left in place. A local `dev` build is replaced by the release. This works once the repository is public.

## Releases

A merge to `main` tags the next patch version and builds the companion. The first release is `v0.1.0`. The one after `v0.1.0` is `v0.1.1`. The workflow tests, then cross-compiles one file for Linux, Mac, and Windows (`amd64` and `arm64`). It attaches those files and `SHA256SUMS` to a GitHub Release, and the release creates the tag.

The repository stays private, so those files are only available to people who can read it. The same release becomes a public download when the repository is made public. No second build is required.

Pushing a tag shaped like `v1.2.3` yourself still builds that exact version. Pull requests run tests only. The workflow is `.github/workflows/release.yml`.
