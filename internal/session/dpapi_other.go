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
)

var (
	sessionMagic   = []byte("MRW1")
	sessionEntropy = []byte("MrW POE2 Filter / pathofexile.com session")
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
	cfgDir, err := os.UserConfigDir()
	if err != nil || cfgDir == "" {
		cfgDir = os.TempDir()
	}
	keyPath := filepath.Join(cfgDir, "PoE2Filtre", "data", ".session.key")
	if raw, err := os.ReadFile(keyPath); err == nil && len(raw) == 32 {
		return raw, nil
	}
	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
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
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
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
