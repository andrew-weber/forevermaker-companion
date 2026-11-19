# ForeverMaker companion

A command-line program that signs this computer in and sends finished quests from the game to the ForeverMaker website. Download and watch come later.

```sh
go test ./...
go run ./cmd/forevermaker setup --wow ~/Games/wow
go run ./cmd/forevermaker login
go run ./cmd/forevermaker whoami
go run ./cmd/forevermaker upload
go run ./cmd/forevermaker watch
go run ./cmd/forevermaker logout
```

`login` opens the website and waits for approval. `whoami` prints `You are authenticated.` when the website accepts the saved session. The session is stored in the user config directory, in `forevermaker/session.json`.

`setup` saves the World of Warcraft folder and the website in `config` beside the session. That directory is `%AppData%\forevermaker` on Windows, `~/Library/Application Support/forevermaker` on Mac, and `~/.config/forevermaker` on Linux. `--url` defaults to `https://forevermaker.xyz`. Later commands use that file. `--origin` or `FOREVERMAKER_ORIGIN` overrides the website for one run. Plain HTTP is allowed only for localhost.

`upload` skips a character file whose bytes were already accepted for this sign-in and website. A changed file is sent again. The record is `uploads.json` beside the session, and it stores hashes rather than the session itself.

`watch` keeps looking at that folder and uploads a character file when its bytes change. Stop it with Ctrl+C. Download is later.

`forevermaker --version` prints `dev` for a local build. A GitHub release build prints the tag, such as `v0.1.0`.

## Releases

GitHub Actions builds the companion when a version tag is pushed. The workflow tests, then cross-compiles one file for Linux, Mac, and Windows (`amd64` and `arm64`). It attaches those files and `SHA256SUMS` to a GitHub Release for that tag.

The repository stays private, so those files are only available to people who can read it. The same release becomes a public download when the repository is made public. No second build is required.

```sh
git tag v0.1.0
git push origin v0.1.0
```

The tag must look like `v1.2.3`. The workflow is `.github/workflows/release.yml`. Pull requests and pushes to `main` run tests only.
