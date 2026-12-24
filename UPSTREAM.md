# Changes for upstream

Hi! The Asciiverse build of termtd carries two small changes, each written so
it can be taken or left as it is. PATCHES.md lists them with the packaging
files.

## Saves in the per-user state folder (`hiscore/statedir.go`)

The three saves are dotfiles in the home folder. The XDG base directory spec
has `$XDG_STATE_HOME` (default `~/.local/state`) for this kind of data, and
Windows has `%LOCALAPPDATA%`. `hiscore.UseStateDir` points the package at
`termtd` in that folder and moves existing saves across once; without the call
everything stays in the home folder, so the package's tests did not change.
File names and the `termtd-v1` format are the same. If you take it, the tty.games
installer's save backup would need the new folder too.

## Session logging (`tui/sessionlog.go`)

`LOG_LEVEL=debug termtd 2>termtd.log` writes every key and click as it
arrives, plus screen, wave, life and clock changes, with `log/slog`. Off by
default. It has helped us with bug reports nobody could reproduce.

Thank you for termtd, and for the pot on the ledge.
