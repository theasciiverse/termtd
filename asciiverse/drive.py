"""Plays termtd for the catalog preview (asciiverse/record-preview.sh).

    python3 -I drive.py <tmux socket> <session> opening|defense [level file]

`opening` walks from the title screen to the lair map. `defense` holds a
Quick Play map: it reads gold and wave from the header, puts each defender on
the free building site whose range covers the most road, upgrades with what
is left, runs at 4x until SHOW_WAVE and then plays on at normal speed.
"""
import math
import re
import subprocess
import sys
import time

SOCK, SESS, MODE = sys.argv[1:4]
SHOW_WAVE, SHOW_SECONDS = 11, 39
OX, OY = 27, 7                     # the 45x13 map's corner in a 100x30 window
T0 = time.time()

# key, roster page, price, range: game/balance.go
KINDS = {
    "gunner": ("1", 1, 50, 3.0), "cannon": ("2", 1, 100, 2.8),
    "frost": ("3", 1, 75, 2.6), "ranger": ("4", 1, 150, 6.0),
    "lightning": ("5", 1, 200, 3.2), "trebuchet": ("6", 1, 250, 5.0),
}
ORDER = ["gunner", "gunner", "frost", "cannon", "gunner", "ranger", "cannon",
         "frost", "lightning", "trebuchet", "gunner", "lightning", "cannon",
         "ranger", "trebuchet", "frost", "lightning"]


def tmux(*args):
    return subprocess.run(["tmux", "-L", SOCK, *args], capture_output=True,
                          text=True).stdout


def key(k, wait=0.12):
    tmux("send-keys", "-t", SESS, k)
    time.sleep(wait)


def click(x, y):
    col, row = OX + x + 1, OY + y + 1
    tmux("send-keys", "-t", SESS, "-l", f"\x1b[<0;{col};{row}M")
    tmux("send-keys", "-t", SESS, "-l", f"\x1b[<0;{col};{row}m")
    time.sleep(0.12)


def header():
    top = tmux("capture-pane", "-p", "-t", SESS)
    gold = re.search(r"⛁\s*(\d+)", top)
    wave = re.search(r"wave (\d+)/", top)
    return top, int(gold[1]) if gold else 0, int(wave[1]) if wave else 0


def opening():
    time.sleep(5.5)
    key("Enter", 3.0)              # the menu
    key("Enter", 6.0)              # Start: the opening film
    key("Escape", 6.0)             # the lair
    tmux("kill-session", "-t", SESS)


def defense():
    rows = open(sys.argv[4]).read().split("\n")
    road = [(x, y) for y, r in enumerate(rows) for x, c in enumerate(r) if c in "-SE"]
    sites = [(x, y) for y, r in enumerate(rows) for x, c in enumerate(r) if c == "."]
    time.sleep(1.0)
    key("f"), key("f")             # 1x, 2x, 4x
    todo, built, shown, upgrades = list(ORDER), [], None, 0
    while shown is None or time.time() - shown < SHOW_SECONDS:
        text, gold, wave = header()
        if "VICTORY" in text or "DEFEAT" in text or not text.strip():
            print(round(time.time() - T0, 1), "ended", wave, file=sys.stderr)
            break
        if shown is None and wave >= SHOW_WAVE:
            shown = time.time()
            key("f")               # back to 1x
            print("show", flush=True)  # record-preview.sh starts recording
        if todo and gold >= KINDS[todo[0]][2]:
            kind = todo.pop(0)
            k, _, _, reach = KINDS[kind]
            def value(site):
                cover = sum(math.dist(site, r) <= reach for r in road)
                crowd = sum(math.dist(site, b) < 2 for b in built)
                return cover - crowd
            site = max(sites, key=value)
            sites.remove(site)
            built.append(site)
            key(k), click(*site), key("Escape")
        elif not todo or (gold >= 160 and len(built) >= 8 and upgrades < len(built)):
            if gold >= 160 and built:
                click(*built[upgrades % len(built)])
                key("u"), key("Escape")
                upgrades += 1
        if shown is None and len(built) >= 3:
            key("n")               # do not wait for the next wave
        time.sleep(0.5 if shown else 0.2)
    key("q", 1.0)
    tmux("kill-session", "-t", SESS)


opening() if MODE == "opening" else defense()
