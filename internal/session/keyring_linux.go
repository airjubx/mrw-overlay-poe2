//go:build linux

package session

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	secretServiceBus  = "org.freedesktop.secrets"
	secretServicePath = dbus.ObjectPath("/org/freedesktop/secrets")
	secretPromptNone  = dbus.ObjectPath("/")
	secretKeyLabel    = "MrW Overlay for POE 2 Session Key"
	kwalletAppID      = "mrw-overlay-poe2"
	kwalletFolder     = "MrW Overlay for POE 2"
	kwalletEntryKey   = "session-master-key"
)

var secretKeyAttrs = map[string]string{
	"application": "mrw-overlay-poe2",
	"key":         "session-master-key",
}

type dbusSecret struct {
	Session     dbus.ObjectPath
	Parameters  []byte
	Value       []byte
	ContentType string
}

func loadKeyringSecret() ([]byte, error) {
	key, err := loadSecretServiceKey()
	if err == nil || errors.Is(err, errKeyNotFound) {
		return key, err
	}
	return loadKWalletKey()
}

func storeKeyringSecret(key []byte) error {
	if err := storeSecretServiceKey(key); err == nil {
		return nil
	}
	return storeKWalletKey(key)
}

func decodeHexKey(raw string) ([]byte, error) {
	b, err := hex.DecodeString(strings.TrimSpace(raw))
	if err != nil || len(b) != 32 {
		return nil, errors.New("invalid keyring session key")
	}
	return b, nil
}

func openSecretServiceSession(conn *dbus.Conn) (dbus.ObjectPath, error) {
	svc := conn.Object(secretServiceBus, secretServicePath)
	var out dbus.Variant
	var sessionPath dbus.ObjectPath
	if err := svc.Call("org.freedesktop.Secret.Service.OpenSession", 0, "plain", dbus.MakeVariant("")).Store(&out, &sessionPath); err != nil {
		return "", err
	}
	if sessionPath == "" || sessionPath == secretPromptNone {
		return "", errors.New("secret service returned empty session")
	}
	return sessionPath, nil
}

func closeSecretServiceSession(conn *dbus.Conn, sessionPath dbus.ObjectPath) {
	if sessionPath != "" && sessionPath != secretPromptNone {
		_ = conn.Object(secretServiceBus, sessionPath).Call("org.freedesktop.Secret.Session.Close", 0).Err
	}
}

func runSecretPrompt(conn *dbus.Conn, promptPath dbus.ObjectPath) error {
	if promptPath == "" || promptPath == secretPromptNone {
		return nil
	}
	matchOpts := []dbus.MatchOption{
		dbus.WithMatchObjectPath(promptPath),
		dbus.WithMatchInterface("org.freedesktop.Secret.Prompt"),
		dbus.WithMatchMember("Completed"),
	}
	if err := conn.AddMatchSignal(matchOpts...); err != nil {
		return err
	}
	defer func() { _ = conn.RemoveMatchSignal(matchOpts...) }()

	sigs := make(chan *dbus.Signal, 2)
	conn.Signal(sigs)
	defer conn.RemoveSignal(sigs)

	if err := conn.Object(secretServiceBus, promptPath).Call("org.freedesktop.Secret.Prompt.Prompt", 0, "").Err; err != nil {
		return err
	}

	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()
	for {
		select {
		case sig := <-sigs:
			if sig == nil || sig.Path != promptPath || !strings.HasSuffix(sig.Name, ".Completed") {
				continue
			}
			if len(sig.Body) < 1 {
				return errors.New("malformed secret service prompt signal")
			}
			if dismissed, _ := sig.Body[0].(bool); dismissed {
				return errors.New("secret service prompt dismissed")
			}
			return nil
		case <-timer.C:
			_ = conn.Object(secretServiceBus, promptPath).Call("org.freedesktop.Secret.Prompt.Dismiss", 0)
			return errors.New("secret service prompt timed out")
		}
	}
}

func unlockSecretObjects(conn *dbus.Conn, objs []dbus.ObjectPath) error {
	svc := conn.Object(secretServiceBus, secretServicePath)
	var unlocked []dbus.ObjectPath
	var prompt dbus.ObjectPath
	if err := svc.Call("org.freedesktop.Secret.Service.Unlock", 0, objs).Store(&unlocked, &prompt); err != nil {
		return err
	}
	return runSecretPrompt(conn, prompt)
}

func loadSecretServiceKey() ([]byte, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	defer conn.Close()

	sessionPath, err := openSecretServiceSession(conn)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	defer closeSecretServiceSession(conn, sessionPath)

	svc := conn.Object(secretServiceBus, secretServicePath)
	var unlocked, locked []dbus.ObjectPath
	if err := svc.Call("org.freedesktop.Secret.Service.SearchItems", 0, secretKeyAttrs).Store(&unlocked, &locked); err != nil {
		return nil, fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}

	var itemPath dbus.ObjectPath
	switch {
	case len(unlocked) > 0:
		itemPath = unlocked[0]
	case len(locked) > 0:
		if err := unlockSecretObjects(conn, locked[:1]); err != nil {
			return nil, fmt.Errorf("%w: %v", errKeyringUnavailable, err)
		}
		itemPath = locked[0]
	default:
		return nil, errKeyNotFound
	}

	var sec dbusSecret
	if err := conn.Object(secretServiceBus, itemPath).Call("org.freedesktop.Secret.Item.GetSecret", 0, sessionPath).Store(&sec); err != nil {
		return nil, fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	return decodeHexKey(string(sec.Value))
}

func storeSecretServiceKey(key []byte) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	defer conn.Close()

	sessionPath, err := openSecretServiceSession(conn)
	if err != nil {
		return fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	defer closeSecretServiceSession(conn, sessionPath)

	svc := conn.Object(secretServiceBus, secretServicePath)
	var colPath dbus.ObjectPath
	if err := svc.Call("org.freedesktop.Secret.Service.ReadAlias", 0, "default").Store(&colPath); err != nil || colPath == "" || colPath == secretPromptNone {
		colPath = dbus.ObjectPath("/org/freedesktop/secrets/aliases/default")
	}
	if err := unlockSecretObjects(conn, []dbus.ObjectPath{colPath}); err != nil {
		return fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}

	props := map[string]dbus.Variant{
		"org.freedesktop.Secret.Item.Label":      dbus.MakeVariant(secretKeyLabel),
		"org.freedesktop.Secret.Item.Attributes": dbus.MakeVariant(secretKeyAttrs),
	}
	sec := dbusSecret{
		Session:     sessionPath,
		Parameters:  []byte{},
		Value:       []byte(hex.EncodeToString(key)),
		ContentType: "text/plain",
	}
	var itemPath, prompt dbus.ObjectPath
	if err := conn.Object(secretServiceBus, colPath).Call("org.freedesktop.Secret.Collection.CreateItem", 0, props, sec, true).Store(&itemPath, &prompt); err != nil {
		return fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	if err := runSecretPrompt(conn, prompt); err != nil {
		return fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	return nil
}

type kwalletEndpoint struct {
	bus  string
	path dbus.ObjectPath
}

var kwalletEndpoints = []kwalletEndpoint{
	{bus: "org.kde.kwalletd6", path: "/modules/kwalletd6"},
	{bus: "org.kde.kwalletd5", path: "/modules/kwalletd5"},
}

func openKWallet(conn *dbus.Conn) (dbus.BusObject, int32, error) {
	for _, ep := range kwalletEndpoints {
		obj := conn.Object(ep.bus, ep.path)
		var walletName string
		if err := obj.Call("org.kde.KWallet.networkWallet", 0).Store(&walletName); err != nil || walletName == "" {
			continue
		}
		var handle int32
		if err := obj.Call("org.kde.KWallet.open", 0, walletName, int64(0), kwalletAppID).Store(&handle); err != nil || handle < 0 {
			continue
		}
		return obj, handle, nil
	}
	return nil, -1, errKeyringUnavailable
}

func loadKWalletKey() ([]byte, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	defer conn.Close()

	obj, handle, err := openKWallet(conn)
	if err != nil {
		return nil, err
	}
	defer func() { _ = obj.Call("org.kde.KWallet.close", 0, handle, false, kwalletAppID).Err }()

	var has bool
	if err := obj.Call("org.kde.KWallet.hasEntry", 0, handle, kwalletFolder, kwalletEntryKey, kwalletAppID).Store(&has); err != nil {
		return nil, fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	if !has {
		return nil, errKeyNotFound
	}
	var val string
	if err := obj.Call("org.kde.KWallet.readPassword", 0, handle, kwalletFolder, kwalletEntryKey, kwalletAppID).Store(&val); err != nil {
		return nil, fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	return decodeHexKey(val)
}

func storeKWalletKey(key []byte) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("%w: %v", errKeyringUnavailable, err)
	}
	defer conn.Close()

	obj, handle, err := openKWallet(conn)
	if err != nil {
		return err
	}
	defer func() { _ = obj.Call("org.kde.KWallet.close", 0, handle, false, kwalletAppID).Err }()

	var rc int32
	if err := obj.Call("org.kde.KWallet.writePassword", 0, handle, kwalletFolder, kwalletEntryKey, hex.EncodeToString(key), kwalletAppID).Store(&rc); err != nil || rc != 0 {
		return fmt.Errorf("%w: kwallet write failed (%v, rc=%d)", errKeyringUnavailable, err, rc)
	}
	return nil
}
