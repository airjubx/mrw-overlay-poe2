//go:build !windows

package session

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

var (
	sessionMagic   = []byte("MRW1")
	sessionEntropy = []byte("MrW POE2 Filter / pathofexile.com session")

	errKeyNotFound        = errors.New("session key not found in keyring")
	errKeyringUnavailable = errors.New("system keyring unavailable")

	secretKeyMu  sync.Mutex
	keyringLoad  = loadKeyringSecret
	keyringStore = storeKeyringSecret
)

func protect(plain []byte) ([]byte, error) {
	key, err := deriveSessionKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ciphertext := gcm.Seal(nil, nonce, plain, sessionEntropy)
	out := make([]byte, 0, len(sessionMagic)+len(nonce)+len(ciphertext))
	out = append(out, sessionMagic...)
	out = append(out, nonce...)
	out = append(out, ciphertext...)
	return out, nil
}

func unprotect(sealed []byte) ([]byte, error) {
	if len(sealed) < len(sessionMagic) || string(sealed[:len(sessionMagic)]) != string(sessionMagic) {
		return nil, errors.New("invalid session payload")
	}
	key, err := deriveSessionKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	rest := sealed[len(sessionMagic):]
	if len(rest) < gcm.NonceSize()+gcm.Overhead() {
		return nil, errors.New("truncated session payload")
	}
	nonce := rest[:gcm.NonceSize()]
	ciphertext := rest[gcm.NonceSize():]
	return gcm.Open(nil, nonce, ciphertext, sessionEntropy)
}

func deriveSessionKey() ([]byte, error) {
	secret, err := loadOrCreateSecretKey()
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	h.Write(sessionEntropy)
	h.Write([]byte{0})
	h.Write(secret)
	h.Write([]byte{0})
	h.Write([]byte(readMachineID()))
	h.Write([]byte{0})
	h.Write([]byte(strconv.Itoa(os.Getuid())))
	sum := h.Sum(nil)
	return sum, nil
}

func loadOrCreateSecretKey() ([]byte, error) {
	secretKeyMu.Lock()
	defer secretKeyMu.Unlock()

	if key, err := keyringLoad(); err == nil && len(key) == 32 {
		return key, nil
	} else if errors.Is(err, errKeyNotFound) {
		// Migrate any legacy key file into the system keyring before generating a new one.
		if legacyKey, legacyPath, ok := readLegacyKeyFile(); ok {
			if storeErr := keyringStore(legacyKey); storeErr == nil {
				_ = os.Remove(legacyPath)
				return legacyKey, nil
			}
		}
		key, genErr := generateSecretKey()
		if genErr != nil {
			return nil, genErr
		}
		if storeErr := keyringStore(key); storeErr == nil {
			return key, nil
		}
	}

	return loadOrCreateFallbackKeyFile()
}

func generateSecretKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}

func legacyKeyPath() string {
	cfgDir, err := os.UserConfigDir()
	if err != nil || cfgDir == "" {
		return ""
	}
	return filepath.Join(cfgDir, "PoE2Filtre", "data", ".session.key")
}

func readLegacyKeyFile() ([]byte, string, bool) {
	p := legacyKeyPath()
	if p == "" {
		return nil, "", false
	}
	raw, err := os.ReadFile(p)
	if err != nil || len(raw) != 32 {
		return nil, "", false
	}
	return raw, p, true
}

func fallbackKeyPath() (string, error) {
	if stateHome := strings.TrimSpace(os.Getenv("XDG_STATE_HOME")); stateHome != "" && filepath.IsAbs(stateHome) {
		return filepath.Join(stateHome, "PoE2Filtre", "keys", "session.key"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", errors.New("cannot determine private user directory for session key")
	}
	return filepath.Join(home, ".local", "state", "PoE2Filtre", "keys", "session.key"), nil
}

func loadOrCreateFallbackKeyFile() ([]byte, error) {
	keyPath, err := fallbackKeyPath()
	if err != nil {
		return nil, err
	}
	if raw, err := os.ReadFile(keyPath); err == nil && len(raw) == 32 {
		return raw, nil
	}

	var key []byte
	legacyKey, legacyPath, hasLegacy := readLegacyKeyFile()
	if hasLegacy {
		key = legacyKey
	} else {
		key, err = generateSecretKey()
		if err != nil {
			return nil, err
		}
	}

	keyDir := filepath.Dir(keyPath)
	if err := os.MkdirAll(keyDir, 0o700); err != nil {
		return nil, err
	}
	_ = os.Chmod(keyDir, 0o700)

	f, err := os.OpenFile(keyPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			if raw, readErr := os.ReadFile(keyPath); readErr == nil && len(raw) == 32 {
				return raw, nil
			}
		}
		return nil, err
	}
	if _, err := f.Write(key); err != nil {
		_ = f.Close()
		_ = os.Remove(keyPath)
		return nil, err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(keyPath)
		return nil, err
	}
	if hasLegacy && legacyPath != keyPath {
		_ = os.Remove(legacyPath)
	}
	return key, nil
}

func readMachineID() string {
	for _, p := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
		if raw, err := os.ReadFile(p); err == nil {
			if id := strings.TrimSpace(string(raw)); id != "" {
				return id
			}
		}
	}
	return ""
}
