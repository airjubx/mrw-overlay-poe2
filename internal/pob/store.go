package pob

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// saved is build.json: the player's build, kept on this computer only.
type saved struct {
	// Code is the build as last loaded, or as PoB saved it after a change
	// made in the window (Edited).
	Code   string    `json:"code"`
	Group  int       `json:"main_group,omitempty"`
	Active int       `json:"main_active,omitempty"`
	Edited bool      `json:"edited,omitempty"`
	At     time.Time `json:"saved_at"`
}

func readSaved(path string) (saved, error) {
	var s saved
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s, nil
		}
		return s, err
	}
	err = json.Unmarshal(b, &s)
	return s, err
}

func writeSaved(path string, s saved) error {
	if path == "" {
		return nil
	}
	if s.Code == "" {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	s.At = time.Now().UTC().Truncate(time.Second)
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
