#!/bin/sh
# Records the 100x30 catalog preview, asciiverse/termtd.cast
# (hub/RECORDING.md), in two takes joined into one: the title, the opening
# film and the lair; then the middle of a defense of the Sunken Garden,
# built and played by asciiverse/drive.py. asciinema records a tmux pane
# (own socket, no status line, no user config) that drive.py plays into, and
# attaches to the second take only when the garden is well defended.
# Takes about three minutes. Needs asciinema 3 and tmux.
#   asciiverse/record-preview.sh ./termtd
set -eu
binary=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
here=$(cd "$(dirname "$0")" && pwd)
home=$(mktemp -d)
trap 'tmux -L avrec kill-server 2>/dev/null; rm -rf "$home"' EXIT
mkdir "$home/bin" && cp "$binary" "$home/bin/termtd"
cd "$home"  # nothing in the recording names a local path
export HOME="$home" XDG_STATE_HOME="$home/state" PATH="$home/bin:$PATH" \
  USER=player LOGNAME=player TERM=xterm-256color COLORTERM=truecolor LANG=C.UTF-8

start() {
  tmux -L avrec -f /dev/null new-session -d -s rec -x 100 -y 30 "$1" \; set -g status off
}
record() {
  asciinema rec --headless --overwrite -q --window-size 100x30 --idle-time-limit 2 \
    --capture-env "TERM,COLORTERM,LANG" --title "termtd" \
    --command "tmux -L avrec attach -t rec" "$1"
}

start "termtd"
python3 -I "$here/drive.py" avrec rec opening &
record opening.cast
wait

start "termtd play -level garden -diff easy"
mkfifo show
python3 -I "$here/drive.py" avrec rec defense "$here/../game/levels/garden.txt" >show &
read -r _ <show
record defense.cast
wait

python3 -I - "$here/termtd.cast" <<'JOIN'
# asciicast v3 times are relative, so the takes simply follow each other;
# the first one ends before tmux leaves the alternate screen
import sys
first = open("opening.cast").read().splitlines()
end = next(i for i, l in enumerate(first) if "\\u001b[?1049l" in l)
second = open("defense.cast").read().splitlines()[1:]
open(sys.argv[1], "w").write("\n".join(first[:end] + second) + "\n")
JOIN
