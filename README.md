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

`watch` keeps looking at that folder and uploads a character file when its bytes change. It also writes accepted quests into the addon when it starts, every five minutes, and when you press R in that terminal. Stop it with Ctrl+C.
