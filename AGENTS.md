# Companion

Go command-line tool, plus a desktop window. Cobra defines the commands. The window calls the auth and upload packages directly. It signs in, saves the World of Warcraft folder, and can start at sign-in. Sync Live turns `watch` on. While it runs, the button says Stop Live Sync and the other controls are disabled. That choice is saved. Sync now, while the loop is off, uploads once and writes accepted quests. A release builds that window for Windows amd64 as `forevermaker-desktop-windows-amd64.exe`, for Linux amd64 as `forevermaker-desktop-linux-amd64`, and for Mac as `forevermaker-desktop-darwin-<arch>.zip`. Talk only to the public website. Do not call the private Go API or embed the gateway credential. `download` writes accepted quests into the addon. `watch` uploads when a character file changes, and checks for accepted quests at the start, about every two seconds, and when R is pressed in that terminal. An upload problem does not stop those checks. `update` replaces this program with the latest public GitHub release after checking `SHA256SUMS`.

```sh
go test ./...
```
