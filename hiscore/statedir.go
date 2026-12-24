package hiscore

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// stateDir is the folder holding the saves once UseStateDir has run. Empty,
// they live in the home folder, as before.
var stateDir string

// saveDir is the folder every save is read from and written to.
func saveDir() (string, error) {
	if stateDir != "" {
		return stateDir, nil
	}
	return os.UserHomeDir()
}

// userStateDir is $XDG_STATE_HOME/termtd where that is set, else
// %LOCALAPPDATA%\termtd on Windows and ~/.local/state/termtd elsewhere.
func userStateDir() (string, error) {
	if xdg := os.Getenv("XDG_STATE_HOME"); filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "termtd"), nil
	}
	if local := os.Getenv("LOCALAPPDATA"); runtime.GOOS == "windows" && filepath.IsAbs(local) {
		return filepath.Join(local, "termtd"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "termtd"), nil
}

// UseStateDir keeps the saves in the per-user state folder instead of loose
// in the home folder. Saves already in the home folder are moved across once,
// when the state folder holds none, so nobody loses a campaign. With readOnly
// nothing is created or moved: saves not moved yet are used where they are.
// A folder that cannot be found or made is no error here: the game starts and
// reports the failed save itself, as it does for any other.
func UseStateDir(readOnly bool) error {
	dir, err := userStateDir()
	if err != nil {
		return nil
	}
	home, homeErr := os.UserHomeDir()
	var old []string
	if homeErr == nil && len(saveNames(dir)) == 0 {
		old = saveNames(home)
	}
	if readOnly {
		if len(old) == 0 {
			stateDir = dir
		}
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		stateDir = dir
		return nil
	}
	for _, name := range old {
		if err := moveSave(filepath.Join(home, name), filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("cannot move %s to %s: %w", name, dir, err)
		}
	}
	stateDir = dir
	return nil
}

// saveNames lists the current and legacy saves present in dir.
func saveNames(dir string) []string {
	var names []string
	for _, prefix := range []string{".termtd-", ".tdef-"} {
		for _, kind := range []string{"hiscores", "journal", "lair"} {
			name := prefix + kind + ".json"
			if _, err := os.Lstat(filepath.Join(dir, name)); err == nil {
				names = append(names, name)
			}
		}
	}
	return names
}

// moveSave renames, or copies and removes when the folders are on different
// file systems. The original goes only after its copy is complete.
func moveSave(from, to string) error {
	if os.Rename(from, to) == nil {
		return nil
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.WriteFile(to, data, 0o644); err != nil {
		os.Remove(to)
		return err
	}
	return os.Remove(from)
}
