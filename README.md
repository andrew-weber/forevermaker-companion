# ForeverMaker companion

A command-line program that signs this computer in to the ForeverMaker website. Upload, download, and watch come later.

```sh
go test ./...
go run ./cmd/forevermaker login
go run ./cmd/forevermaker whoami
go run ./cmd/forevermaker logout
```

`login` opens the website and waits for approval. `whoami` prints `You are authenticated.` when the website accepts the saved session. The session is stored in the user config directory, in `forevermaker/session.json`.

`login` and `whoami` use `https://forevermaker.xyz` unless you pass `--origin` or set `FOREVERMAKER_ORIGIN`. A local website is `--origin http://localhost:3000`. Plain HTTP is allowed only for localhost.
