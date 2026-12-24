# termtd (Asciiverse packaging)

Ben Chapman's termtd (Go, standard library only, MIT), packaged for the
Asciiverse catalog (id `termtd`, kind `game`, genre `tower defense`). Not our
code: the game stays as its author made it; list every change in PATCHES.md
and keep each one offerable upstream (UPSTREAM.md).

- `upstream` is github.com/0xbenc/termtd (branch `main`); ours is branch
  `asciiverse` (from the `v1.4.4` tag), `origin` github.com/theasciiverse/termtd.
- Never push upstream's tags, and keep upstream's workflows off this branch:
  they fire on `v*` tags.
- Build: `CGO_ENABLED=0 go build -trimpath .`; test: `go test ./...`.
- Release: tag `v<upstream version>-av.<n>` and push it;
  `.github/workflows/asciiverse-release.yml` cross-builds all six targets.
- Saves live in `$XDG_STATE_HOME/termtd`. Tests and scripted runs always set a
  scratch `HOME` and `XDG_STATE_HOME` in the same command (saves in the home
  folder are moved on first start).
- Maps draw at double size from 92x32; at 100x30 they are single size.
- Preview: `asciiverse/record-preview.sh ./termtd`.
- Catalog drafts: `asciiverse/termtd.toml` and `.md`, copied to hub.
