package appconfig

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
)

func (doc document) requiresKey() bool {
	if doc.KeyID != "" || doc.invalidKeyID {
		return true
	}
	for _, instance := range doc.Fork.Instances {
		if instance.Token != "" {
			return true
		}
	}
	if doc.CM != nil {
		for _, profile := range doc.CM.Profiles {
			if profile.APIKey != "" {
				return true
			}
		}
	}
	if doc.Tunnel != nil {
		for _, connection := range doc.Tunnel.Connections {
			if connection.Token != "" {
				return true
			}
		}
	}
	return false
}

func masterKeyID(master []byte) string {
	digest := sha256.Sum256(master)
	return hex.EncodeToString(digest[:])
}

func (store *Store) readKeys(doc document) (configKeys, error) {
	if doc.KeyID == "" {
		return configKeys{}, errors.New("missing or invalid configuration keyId; restore the matching config.json and config.key")
	}
	master, err := store.readMasterKey()
	if err != nil {
		return configKeys{}, fmt.Errorf("read configuration key (restore the matching config.key): %w", err)
	}
	if masterKeyID(master) != doc.KeyID {
		return configKeys{}, errors.New("configuration key mismatch; restore the matching config.json and config.key")
	}
	return deriveKeys(master)
}

// bindKeys runs under the config lock. A valid key can outlive its document,
// e.g. when a previous configuration publication failed.
func (store *Store) bindKeys(doc *document) (configKeys, error) {
	if doc.requiresKey() {
		return store.readKeys(*doc)
	}
	if err := ensurePrivateDirectory(store.keyDirectory); err != nil {
		return configKeys{}, fmt.Errorf("prepare configuration key directory: %w", err)
	}
	master, err := store.readMasterKey()
	if errors.Is(err, os.ErrNotExist) {
		if err := store.createMasterKey(); err != nil {
			return configKeys{}, fmt.Errorf("create configuration key: %w", err)
		}
		master, err = store.readMasterKey()
	}
	if err != nil {
		return configKeys{}, fmt.Errorf("read configuration key: %w", err)
	}
	doc.KeyID = masterKeyID(master)
	return deriveKeys(master)
}

func (store *Store) createMasterKey() error {
	master := make([]byte, keyLength)
	if _, err := io.ReadFull(store.random, master); err != nil {
		return err
	}
	candidate, err := writePrivateCandidate(store.keyDirectory, ".config.key.candidate-*", master)
	if err != nil {
		return err
	}
	defer os.Remove(candidate)
	// Link publishes the complete file without replacing an existing key,
	// even when different config directories share the same user data root.
	if err := os.Link(candidate, store.keyPath()); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}

func (store *Store) readMasterKey() ([]byte, error) {
	path := store.keyPath()
	directory, err := os.Lstat(store.keyDirectory)
	if err != nil {
		return nil, err
	}
	if !directory.IsDir() {
		return nil, errors.New("configuration key directory must be a real directory")
	}
	if runtime.GOOS == "windows" {
		if err := windowsacl.VerifyPrivateDirectory(store.keyDirectory); err != nil {
			return nil, fmt.Errorf("configuration key directory: %w", err)
		}
	} else if directory.Mode().Perm() != 0o700 {
		return nil, errors.New("configuration key directory must have permissions 0700")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("config.key must be a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, opened) || !opened.Mode().IsRegular() {
		return nil, errors.New("config.key changed while opening")
	}
	if runtime.GOOS == "windows" {
		if err := windowsacl.VerifyPrivatePath(path); err != nil {
			return nil, err
		}
	} else if opened.Mode().Perm() != 0o600 {
		return nil, errors.New("config.key must have permissions 0600")
	}
	master, err := io.ReadAll(io.LimitReader(file, keyLength+1))
	if err != nil {
		return nil, err
	}
	if len(master) != keyLength {
		return nil, errors.New("config.key must contain exactly 32 bytes")
	}
	return master, nil
}
