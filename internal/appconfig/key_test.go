package appconfig

import (
	"bytes"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
)

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func assertMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no file at %s, got %v", path, err)
	}
}

func TestKeyInitializationAndReuse(t *testing.T) {
	store := semanticStore(t, map[string]string{"YCY_CM_API_KEY": "from-env", "YCY_CM_MODEL": "model", "YCY_CM_BASE_URL": "https://provider.example"})
	if _, err := store.ListCMProfiles(); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ListForkInstances(); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ListTunnelConnections(); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ResolveCMProfile(CMResolveOptions{}); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, store.configDirectory)
	assertMissing(t, store.keyDirectory)
	if _, err := store.ReadTunnelConnections(); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(readFixture(t, store.configPath()), []byte("keyId")) {
		t.Fatal("empty config already bound")
	}
	assertMissing(t, store.keyDirectory)
	server := &url.URL{Scheme: "https", Host: "example.com"}
	id, err := store.TunnelInstanceID(server, "token")
	if err != nil {
		t.Fatal(err)
	}
	master := readFixture(t, store.keyPath())
	if len(master) != 32 {
		t.Fatalf("key length = %d", len(master))
	}
	digest := sha256.Sum256(master)
	doc, _, err := store.readDocument()
	if err != nil || doc.KeyID != hex.EncodeToString(digest[:]) {
		t.Fatalf("wrong key binding: %v", err)
	}
	expected, err := hkdf.Key(sha256.New, master, nil, "hackycy/cli/tunnel-instance/v1", 32)
	if err != nil || id != tunnelConnectionID(server.String(), "token", expected) {
		t.Fatalf("wrong instance key: %v", err)
	}
	if err := store.AddCMProfile("test", "https://provider.example", "model", "saved-api-key"); err != nil {
		t.Fatal(err)
	}
	doc, _, err = store.readDocument()
	if err != nil {
		t.Fatal(err)
	}
	encryption, err := hkdf.Key(sha256.New, master, nil, "hackycy/cli/config/v1", 32)
	if err != nil {
		t.Fatal(err)
	}
	if apiKey, err := decryptValue(doc.CM.Profiles["test"].APIKey, encryption); err != nil || apiKey != "saved-api-key" {
		t.Fatalf("wrong config key: %v", err)
	}
	if _, err := store.RemoveCMProfile("test"); err != nil {
		t.Fatal(err)
	}
	doc, _, err = store.readDocument()
	if err != nil || doc.KeyID != hex.EncodeToString(digest[:]) {
		t.Fatal("last credential removal lost key binding")
	}
	if err := os.Remove(store.configPath()); err != nil {
		t.Fatal(err)
	}
	if next, err := store.TunnelInstanceID(server, "token"); err != nil || next != id {
		t.Fatalf("lost instance identity: %v", err)
	}
	if !bytes.Equal(master, readFixture(t, store.keyPath())) {
		t.Fatal("replaced orphaned key")
	}
}

func TestPairedFilesRestoreAndIgnoreOldPaths(t *testing.T) {
	original, restored := testStore(t), testStore(t)
	old := filepath.Join(filepath.Dir(filepath.Dir(original.configDirectory)), ".ycy-cli", "config.json")
	if err := os.MkdirAll(filepath.Dir(old), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("invalid old document"), 0o600); err != nil {
		t.Fatal(err)
	}
	server := &url.URL{Scheme: "https", Host: "example.com"}
	if err := original.SaveForkInstance("fork", ForkInput{Host: "example.com", Token: "fork-secret"}); err != nil {
		t.Fatal(err)
	}
	if err := original.AddCMProfile("cm", "https://provider.example", "model", "cm-secret"); err != nil {
		t.Fatal(err)
	}
	if err := original.RememberTunnelConnection(server, "tunnel-secret", time.Now()); err != nil {
		t.Fatal(err)
	}
	if string(readFixture(t, old)) != "invalid old document" {
		t.Fatal("old config was changed")
	}
	config := readFixture(t, original.configPath())
	for _, value := range []string{"fork-secret", "cm-secret", "tunnel-secret", `"salt"`, string(readFixture(t, original.keyPath()))} {
		if bytes.Contains(config, []byte(value)) {
			t.Fatal("config contains a secret or obsolete salt")
		}
	}
	for src, dst := range map[string]string{original.configPath(): restored.configPath(), original.keyPath(): restored.keyPath()} {
		if err := ensurePrivateDirectory(filepath.Dir(dst)); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, readFixture(t, src), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := windowsacl.RestrictPrivatePath(dst); err != nil {
			t.Fatal(err)
		}
	}
	if fork, ok, err := restored.ForkInstance("fork"); err != nil || !ok || fork.Token != "fork-secret" {
		t.Fatalf("restored fork: %v", err)
	}
	if cm, err := restored.ResolveCMProfile(CMResolveOptions{}); err != nil || cm.APIKey != "cm-secret" {
		t.Fatalf("restored cm: %v", err)
	}
	before, err := original.TunnelInstanceID(server, "tunnel-secret")
	if err != nil {
		t.Fatal(err)
	}
	if entries, err := restored.ReadTunnelConnections(); err != nil || len(entries) != 1 || entries[0].ID != before || entries[0].Token != "tunnel-secret" {
		t.Fatalf("restored tunnel: %v", err)
	}
}

func TestInvalidKeyProtectsCredentials(t *testing.T) {
	for _, scenario := range []string{"missing", "short", "long", "mismatch", "symlink", "directory", "permissions", "directory permissions", "missing keyId", "invalid keyId"} {
		t.Run(scenario, func(t *testing.T) {
			store := testStore(t)
			server := &url.URL{Scheme: "https", Host: "example.com"}
			if err := store.RememberTunnelConnection(server, "saved-token", time.Now()); err != nil {
				t.Fatal(err)
			}
			path := store.keyPath()
			var err error
			switch scenario {
			case "missing":
				err = os.Remove(path)
			case "short":
				err = os.WriteFile(path, []byte("short"), 0o600)
			case "long":
				err = os.WriteFile(path, make([]byte, 33), 0o600)
			case "mismatch":
				err = os.WriteFile(path, bytes.Repeat([]byte("x"), 32), 0o600)
			case "symlink":
				target := path + ".target"
				if err := os.Rename(path, target); err != nil {
					t.Fatal(err)
				}
				err = os.Symlink(target, path)
				if err != nil && runtime.GOOS == "windows" {
					t.Skipf("symlinks unavailable: %v", err)
				}
			case "directory":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				err = os.Mkdir(path, 0o700)
			case "permissions", "directory permissions":
				if runtime.GOOS == "windows" {
					t.Skip("see Windows ACL tests")
				}
				if scenario == "directory permissions" {
					err = os.Chmod(store.keyDirectory, 0o755)
				} else {
					err = os.Chmod(path, 0o644)
				}
			case "missing keyId", "invalid keyId":
				doc, _, readErr := store.readDocument()
				if readErr != nil {
					t.Fatal(readErr)
				}
				doc.KeyID = ""
				if scenario == "invalid keyId" {
					doc.KeyID = "wrong"
				}
				err = store.publishDocument(doc)
			}
			if err != nil {
				t.Fatal(err)
			}
			before := readFixture(t, store.configPath())
			keyBefore, _ := os.ReadFile(path)
			if _, err := store.ListCMProfiles(); err != nil {
				t.Fatal(err)
			}
			if _, err := store.ListForkInstances(); err != nil {
				t.Fatal(err)
			}
			if _, err := store.ListTunnelConnections(); err == nil {
				t.Fatal("masked key error as empty catalog")
			}
			if _, err := store.ReadTunnelConnections(); err == nil {
				t.Fatal("read accepted bad key")
			}
			if _, err := store.TunnelInstanceID(server, "saved-token"); err == nil {
				t.Fatal("generated new ID")
			}
			if err := store.RememberTunnelConnection(server, "next-token", time.Now()); err == nil || strings.Contains(err.Error(), "next-token") {
				t.Fatal("unsafe tunnel write or error")
			}
			if err := store.AddCMProfile("new", "url", "model", "secret"); err == nil {
				t.Fatal("overwrote existing config")
			}
			if _, err := store.RemoveTunnelConnection("missing"); err == nil {
				t.Fatal("permitted deletion")
			}
			if !bytes.Equal(before, readFixture(t, store.configPath())) {
				t.Fatal("config changed")
			}
			keyAfter, _ := os.ReadFile(path)
			if !bytes.Equal(keyBefore, keyAfter) {
				t.Fatal("key changed")
			}
			if scenario == "missing" {
				assertMissing(t, path)
			}
		})
	}
}

func TestUnboundConfigurationOnlyInitializesKeyForCredentials(t *testing.T) {
	store := testStore(t)
	writeConfigFixture(t, store, `{"cm":{"profiles":{"work":{"model":"initial"}}}}`)
	if err := store.SetCMProfileValue("missing", "apiKey", "secret"); err == nil {
		t.Fatal("accepted a missing profile")
	}
	if err := store.SetCMProfileValue("work", "temperature", "bad"); err == nil {
		t.Fatal("accepted an invalid temperature")
	}
	if err := store.SetCMProfileValue("work", "model", "updated"); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, store.keyDirectory)
	if err := store.SetCMProfileValue("work", "apiKey", "secret"); err != nil {
		t.Fatal(err)
	}
	if len(readFixture(t, store.keyPath())) != keyLength {
		t.Fatal("missing key after first credential")
	}
}

func TestFirstCredentialFailureDoesNotPublishConfiguration(t *testing.T) {
	for _, scenario := range []string{"blocked directory", "invalid existing key", "random source failure"} {
		t.Run(scenario, func(t *testing.T) {
			store := testStore(t)
			blocked := store.keyPath()
			if scenario == "blocked directory" {
				blocked = store.keyDirectory
			}
			if scenario == "random source failure" {
				// Supply only enough randomness for the lock owner UUID.
				store.random = bytes.NewReader(make([]byte, 16))
			} else {
				if err := ensurePrivateDirectory(filepath.Dir(blocked)); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(blocked, []byte("preserve"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if err := store.SaveForkInstance("test", ForkInput{Token: "secret"}); err == nil {
				t.Fatal("expected key initialization failure")
			}
			assertMissing(t, store.configPath())
			assertMissing(t, store.lockPath())
			if scenario == "random source failure" {
				assertMissing(t, store.keyPath())
			} else if string(readFixture(t, blocked)) != "preserve" {
				t.Fatal("overwrote existing path")
			}
		})
	}
}

func TestMalformedBindingCannotBeReinitialized(t *testing.T) {
	for _, value := range []string{`""`, `null`, `true`, `123`} {
		t.Run(value, func(t *testing.T) {
			store := testStore(t)
			original := `{"keyId":` + value + `}`
			writeConfigFixture(t, store, original)
			if err := store.AddCMProfile("test", "url", "model", "secret"); err == nil || !strings.Contains(err.Error(), "keyId") {
				t.Fatalf("expected a binding error, got %v", err)
			}
			assertMissing(t, store.keyDirectory)
			if string(readFixture(t, store.configPath())) != original {
				t.Fatal("changed config")
			}
		})
	}
}

func TestFailedConfigurationPublicationRetainsKey(t *testing.T) {
	store := testStore(t)
	store.replaceConfigFile = func(string, string) error { return errors.New("publication failed") }
	if err := store.AddCMProfile("work", "url", "model", "secret"); err == nil {
		t.Fatal("expected failure")
	}
	assertMissing(t, store.configPath())
	assertMissing(t, store.lockPath())
	key := readFixture(t, store.keyPath())
	store.replaceConfigFile = replaceConfigFile
	if err := store.AddCMProfile("work", "url", "model", "secret"); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(key, readFixture(t, store.keyPath())) {
		t.Fatal("retry replaced key")
	}
	if err := store.createMasterKey(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(key, readFixture(t, store.keyPath())) {
		t.Fatal("second publication replaced key")
	}
	entries, err := os.ReadDir(store.keyDirectory)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected candidate residue: %v", err)
	}
}

func TestPrivateConfigAndKeyPaths(t *testing.T) {
	store := testStore(t)
	for _, dir := range []string{store.configDirectory, store.keyDirectory} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" {
			if err := os.Chmod(filepath.Dir(dir), 0o750); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := store.SaveForkInstance("test", ForkInput{Token: "test"}); err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{store.configDirectory: 0o700, store.keyDirectory: 0o700, store.configPath(): 0o600, store.keyPath(): 0o600} {
		if runtime.GOOS == "windows" {
			verify := windowsacl.VerifyPrivatePath
			if mode == 0o700 {
				verify = windowsacl.VerifyPrivateDirectory
			}
			if err := verify(path); err != nil {
				t.Fatalf("private ACL %s: %v", path, err)
			}
			continue
		}
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != mode {
			t.Errorf("expected %04o for %s: %v", mode, path, err)
		}
		if mode == 0o700 {
			if info, err := os.Stat(filepath.Dir(path)); err != nil || info.Mode().Perm() != 0o750 {
				t.Errorf("shared parent changed: %v", err)
			}
		}
	}
}

func TestConcurrentFirstConfigWrite(t *testing.T) {
	const helper = "YCY_TEST_CONFIG_WRITER"
	if name := os.Getenv(helper); name != "" {
		store, err := New(Dependencies{})
		if err != nil {
			t.Fatal(err)
		}
		if err := store.SaveForkInstance(name, ForkInput{Token: "token-" + name}); err != nil {
			t.Fatal(err)
		}
		return
	}
	home := t.TempDir()
	for _, key := range []string{"HOME", "USERPROFILE", "XDG_DATA_HOME", "LOCALAPPDATA"} {
		t.Setenv(key, "")
	}
	t.Setenv("HOME", home)
	const count = 5
	results := make(chan error, count)
	for i := range count {
		command := exec.Command(os.Args[0], "-test.run=^TestConcurrentFirstConfigWrite$")
		command.Env = append(os.Environ(), fmt.Sprintf("%s=writer-%d", helper, i))
		go func() {
			output, err := command.CombinedOutput()
			if err != nil {
				err = fmt.Errorf("%w: %s", err, output)
			}
			results <- err
		}()
	}
	for range count {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	store, err := New(Dependencies{})
	if err != nil {
		t.Fatal(err)
	}
	for i := range count {
		name := fmt.Sprintf("writer-%d", i)
		if fork, ok, err := store.ForkInstance(name); err != nil || !ok || fork.Token != "token-"+name {
			t.Errorf("%s missing or encrypted with a different key: %v", name, err)
		}
	}
}
