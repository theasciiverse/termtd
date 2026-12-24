package hiscore

import (
	"os"
	"path/filepath"
	"testing"
)

func scratchState(t *testing.T) (home, state string) {
	t.Helper()
	home, state = t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_STATE_HOME", state)
	t.Cleanup(func() { stateDir = "" })
	return home, filepath.Join(state, "termtd")
}

func TestUseStateDirMovesHomeSavesOnce(t *testing.T) {
	home, dir := scratchState(t)
	if err := os.WriteFile(filepath.Join(home, ".termtd-hiscores.json"), []byte(`{"hub":7}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := UseStateDir(true); err != nil {
		t.Fatal(err)
	}
	if got := Load()["hub"]; got != 7 {
		t.Fatalf("read-only score = %d, want 7", got)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("read-only use created the state folder")
	}
	if err := UseStateDir(false); err != nil {
		t.Fatal(err)
	}
	if got := Load()["hub"]; got != 7 {
		t.Fatalf("moved score = %d, want 7", got)
	}
	if left := saveNames(home); len(left) != 0 {
		t.Fatalf("left in home: %v", left)
	}
	if err := SaveLair(&Lair{Tokens: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".termtd-lair.json")); err != nil {
		t.Fatal(err)
	}
	if err := ResetProgress(); err != nil {
		t.Fatal(err)
	}
	if left := saveNames(dir); len(left) != 0 {
		t.Fatalf("reset left: %v", left)
	}
}

func TestUseStateDirKeepsNewerSaves(t *testing.T) {
	home, dir := scratchState(t)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for folder, data := range map[string]string{home: `{"hub":1}`, dir: `{"hub":9}`} {
		if err := os.WriteFile(filepath.Join(folder, ".termtd-hiscores.json"), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := UseStateDir(false); err != nil {
		t.Fatal(err)
	}
	if got := Load()["hub"]; got != 9 {
		t.Fatalf("score = %d, want 9", got)
	}
	if len(saveNames(home)) != 1 {
		t.Fatal("the home folder's save was touched")
	}
}
