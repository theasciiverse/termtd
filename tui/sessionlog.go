package tui

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/0xbenc/termtd/game"
)

// Session logging: off unless LOG_LEVEL is set, then written to stderr, e.g.
// `LOG_LEVEL=debug termtd 2>termtd.log`. Debug logs every key and click as it
// arrives and a snapshot of the defense twice a second; info logs only what
// changed: the screen, the wave, breaches, pauses and the result.
var logger = newLogger()

func newLogger() *slog.Logger {
	var level slog.Level
	switch strings.ToLower(os.Getenv("LOG_LEVEL")) {
	case "debug", "trace":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		return slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}

func logEvent(e Event) {
	logger.Debug("input", "key", int(e.Key), "rune", string(e.Rune),
		"mouse", e.Mouse, "button", e.Btn, "press", e.Press, "x", e.X, "y", e.Y)
}

// sessionLog remembers what the last frame looked like, to log changes only.
type sessionLog struct {
	started  bool
	screen   Screen
	w, h     int
	defense  *game.State
	wave     int
	active   bool
	lives    int
	paused   bool
	speed    float64
	over     bool
	snapshot time.Time
}

// frame runs once per drawn frame.
func (l *sessionLog) frame(a *App, now time.Time) {
	if w, h := a.termSize(); !l.started || w != l.w || h != l.h {
		logger.Info("terminal", "cols", w, "rows", h)
		l.w, l.h = w, h
	}
	if !l.started || a.screen != l.screen {
		logger.Info("screen", "id", int(a.screen))
		l.screen = a.screen
	}
	l.started = true
	if a.screen != ScreenGame || a.g == nil {
		return
	}
	g := a.g
	if g != l.defense {
		logger.Info("defense", "level", a.level, "difficulty", diffIndex(a.diff), "campaign", a.fromOW)
		*l = sessionLog{started: true, screen: l.screen, w: l.w, h: l.h,
			defense: g, lives: g.Lives, paused: a.ui.Paused, speed: float64(a.ui.Speed)}
	}
	if g.Wave != l.wave || g.WaveActive != l.active {
		logger.Info("wave", "wave", g.Wave, "active", g.WaveActive, "gold", g.Gold, "lives", g.Lives)
		l.wave, l.active = g.Wave, g.WaveActive
	}
	if g.Lives != l.lives {
		logger.Info("lives", "from", l.lives, "to", g.Lives, "wave", g.Wave)
		l.lives = g.Lives
	}
	if speed := float64(a.ui.Speed); a.ui.Paused != l.paused || speed != l.speed {
		logger.Info("clock", "paused", a.ui.Paused, "speed", speed)
		l.paused, l.speed = a.ui.Paused, speed
	}
	if over := g.Status != game.StatusRunning; over && !l.over {
		logger.Info("result", "won", g.Status == game.StatusVictory, "wave", g.Wave, "score", g.Score)
		l.over = true
	}
	if now.Sub(l.snapshot) >= 500*time.Millisecond {
		l.snapshot = now
		logger.Debug("state", "wave", g.Wave, "gold", g.Gold, "lives", g.Lives, "score", g.Score,
			"towers", len(g.Towers), "enemies", len(g.Enemies),
			"cursor_x", a.ui.Cursor.X, "cursor_y", a.ui.Cursor.Y,
			"placing", int(a.ui.Placing), "selected", a.ui.Selected)
	}
}
