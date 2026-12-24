# Changes from upstream

This is the Asciiverse packaging of [termtd](https://github.com/0xbenc/termtd)
by Ben Chapman, a tower defense in Go with no modules outside the standard
library. Upstream is the `upstream` remote; this build is upstream's `v1.4.4`
tag (2026-10-17). The `asciiverse` branch carries the changes below, one
commit each (UPSTREAM.md).

## The game

Unchanged: same maps, waves, balance, story, art and texts, and the same save
format, `termtd-v1`. All data is compiled in, so the binary stands alone. The
game opens no network connection and has no update check; upstream updates
through Homebrew, itch.io or its own installer.

## Code

- **State folder** (`hiscore/statedir.go`, new; called from `main.go`):
  campaign, journal and high scores were loose dotfiles in the home folder.
  They now live in `$XDG_STATE_HOME/termtd` (default
  `~/.local/state/termtd`; on Windows without that variable
  `%LOCALAPPDATA%\termtd`), under the same file names. Saves found in the
  home folder are moved across once, when the state folder holds none.
  `termtd saves` stays read-only: it moves nothing and reports the saves
  where they are. `PLAYING.md` names the new folder. Tests in
  `hiscore/statedir_test.go`; upstream's own tests run unchanged.
- **Session logging** (`tui/sessionlog.go`, new; two calls in
  `tui/app.go`): off unless `LOG_LEVEL` is set, then to stderr:
  `LOG_LEVEL=debug termtd 2>termtd.log` records every key and click, screen
  changes, waves, lives, pauses, speed, results and a snapshot of the defense
  twice a second.

## Packaging

- Upstream's workflows (`ci.yml`, `release.yml`, `publish.yml`) are removed on
  this branch: they run on every `v*` tag and publish to upstream's own
  Homebrew tap, itch.io page and installer.
- `.github/workflows/asciiverse-release.yml` (new): runs the tests, then makes
  av archives for Linux (static), macOS and Windows, each x86-64 and ARM64,
  plus SHA256SUMS, cross-built with cgo off on one runner.
- `.github/workflows/asciiverse-smoke.yml`, `asciiverse/smoke-local.py` (new):
  hub's smoke test on six machines against this repo's own release, for the
  time before the title is in the public catalog.
- `asciiverse/record-preview.sh`, `asciiverse/drive.py` (new): the catalog
  preview.
- `asciiverse/termtd.toml`, `asciiverse/termtd.md`, `asciiverse/termtd.cast`
  (new): the catalog manifest, store page and preview.
- `CLAUDE.md`, `PATCHES.md`, `UPSTREAM.md` (new): notes.
