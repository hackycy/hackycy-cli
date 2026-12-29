package appconfig

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

const (
	configFileName = "config.json"
	configLockName = ".config.lock"
	keyFileName    = "config.key"
)

// Dependencies supplies process facts that appconfig owns.
type Dependencies struct {
	Environment func(string) string
	UserHomeDir func() (string, error)
}

// Store is the sole semantic owner of the local config.json document.
type Store struct {
	configDirectory   string
	environment       func(string) string
	random            io.Reader
	keyDirectory      string
	now               func() time.Time
	sleep             func(time.Duration)
	pid               int
	processAlive      func(int) (bool, error)
	newLockID         func() (string, error)
	replaceConfigFile func(string, string) error
	lockTimeout       time.Duration
	lockRetry         time.Duration
	lockGrace         time.Duration
}

// New constructs a Store without creating configuration state.
func New(dependencies Dependencies) (*Store, error) {
	if dependencies.Environment == nil {
		dependencies.Environment = os.Getenv
	}
	if dependencies.UserHomeDir == nil {
		dependencies.UserHomeDir = os.UserHomeDir
	}
	home, err := resolveHomeDirectory(dependencies.Environment, dependencies.UserHomeDir)
	if err != nil {
		return nil, err
	}
	store := &Store{
		configDirectory:   filepath.Join(home, ".hackycy", "cli"),
		environment:       dependencies.Environment,
		random:            rand.Reader,
		keyDirectory:      configKeyDirectory(home, runtime.GOOS, dependencies.Environment),
		now:               time.Now,
		sleep:             time.Sleep,
		pid:               os.Getpid(),
		processAlive:      nativeProcessAlive,
		replaceConfigFile: replaceConfigFile,
		lockTimeout:       10 * time.Second,
		lockRetry:         25 * time.Millisecond,
		lockGrace:         time.Second,
	}
	store.newLockID = func() (string, error) {
		return randomUUID(store.random)
	}
	return store, nil
}

func resolveHomeDirectory(environment func(string) string, userHomeDir func() (string, error)) (string, error) {
	for _, key := range []string{"USERPROFILE", "HOME"} {
		if value := environment(key); value != "" {
			return value, nil
		}
	}
	home, err := userHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home directory: %w", err)
	}
	if home == "" {
		return "", errors.New("resolve user home directory: empty path")
	}
	return home, nil
}

func (store *Store) configPath() string {
	return filepath.Join(store.configDirectory, configFileName)
}

func (store *Store) lockPath() string {
	return filepath.Join(store.configDirectory, configLockName)
}

func configKeyDirectory(home, platform string, environment func(string) string) string {
	var root string
	switch platform {
	case "windows":
		root = environment("LOCALAPPDATA")
		if !filepath.IsAbs(root) {
			root = filepath.Join(home, "AppData", "Local")
		}
	case "darwin":
		root = filepath.Join(home, "Library", "Application Support")
	default:
		root = environment("XDG_DATA_HOME")
		if !filepath.IsAbs(root) {
			root = filepath.Join(home, ".local", "share")
		}
	}
	return filepath.Join(root, "hackycy", "cli")
}

func (store *Store) keyPath() string {
	return filepath.Join(store.keyDirectory, keyFileName)
}
