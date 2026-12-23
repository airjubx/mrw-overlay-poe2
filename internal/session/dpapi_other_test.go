//go:build !windows

package session

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stubKeyring(t *testing.T, load func() ([]byte, error), store func([]byte) error) {
	t.Helper()
	origLoad, origStore := keyringLoad, keyringStore
	keyringLoad, keyringStore = load, store
	t.Cleanup(func() {
		keyringLoad, keyringStore = origLoad, origStore
	})
}

func TestSessionKeyUsesSystemKeyringWhenAvailable(t *testing.T) {
	var stored []byte
	stubKeyring(t,
		func() ([]byte, error) {
			if len(stored) == 32 {
				return stored, nil
			}
			return nil, errKeyNotFound
		},
		func(k []byte) error {
			stored = append([]byte(nil), k...)
			return nil
		},
	)

	stateDir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", stateDir)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	s := New(t.TempDir())
	if err := s.Save(fake); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if len(stored) != 32 {
		t.Fatalf("expected 32-byte key stored in keyring, got %d", len(stored))
	}
	if got := s.Load(); got != fake {
		t.Fatalf("Load() = %q, want %q", got, fake)
	}
	fallbackPath := filepath.Join(stateDir, "PoE2Filtre", "keys", "session.key")
	if _, err := os.Stat(fallbackPath); !os.IsNotExist(err) {
		t.Fatalf("fallback key file %q should not be created when keyring works", fallbackPath)
	}
}

func TestSessionKeyMigratesLegacyFileIntoKeyring(t *testing.T) {
	var stored []byte
	stubKeyring(t,
		func() ([]byte, error) {
			if len(stored) == 32 {
				return stored, nil
			}
			return nil, errKeyNotFound
		},
		func(k []byte) error {
			stored = append([]byte(nil), k...)
			return nil
		},
	)

	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	legacyPath := filepath.Join(cfgDir, "PoE2Filtre", "data", ".session.key")
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o700); err != nil {
		t.Fatal(err)
	}
	legacyKey := bytes.Repeat([]byte{0x42}, 32)
	if err := os.WriteFile(legacyPath, legacyKey, 0o600); err != nil {
		t.Fatal(err)
	}

	gotKey, err := loadOrCreateSecretKey()
	if err != nil {
		t.Fatalf("loadOrCreateSecretKey() error = %v", err)
	}
	if !bytes.Equal(gotKey, legacyKey) {
		t.Fatalf("migrated key mismatch")
	}
	if !bytes.Equal(stored, legacyKey) {
		t.Fatalf("legacy key was not saved into keyring")
	}
	if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
		t.Fatalf("legacy key file %q was not removed after migration", legacyPath)
	}
}

func TestSessionKeyFallbackUsesPrivateStateDirNotConfigOrTmp(t *testing.T) {
	stubKeyring(t,
		func() ([]byte, error) { return nil, errKeyringUnavailable },
		func([]byte) error { return errKeyringUnavailable },
	)

	cfgDir := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	t.Setenv("XDG_STATE_HOME", stateDir)

	s := New(filepath.Join(cfgDir, "PoE2Filtre"))
	if err := s.Save(fake); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if got := s.Load(); got != fake {
		t.Fatalf("Load() = %q, want %q", got, fake)
	}

	keyPath := filepath.Join(stateDir, "PoE2Filtre", "keys", "session.key")
	fi, err := os.Stat(keyPath)
	if err != nil {
		t.Fatalf("expected fallback key at %q: %v", keyPath, err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Fatalf("fallback key permissions = %o, want 0600", perm)
	}
	if strings.HasPrefix(keyPath, filepath.Dir(s.path)) {
		t.Fatalf("fallback key %q sits beside session file %q", keyPath, s.path)
	}
}

func TestSessionKeyRefusesTempDirFallback(t *testing.T) {
	stubKeyring(t,
		func() ([]byte, error) { return nil, errKeyringUnavailable },
		func([]byte) error { return errKeyringUnavailable },
	)

	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "")

	if _, err := loadOrCreateSecretKey(); err == nil {
		t.Fatal("expected error when no keyring and no private user directory are available")
	}
}
