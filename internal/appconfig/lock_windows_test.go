//go:build windows

package appconfig

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestConfigLockPreservesInheritedAccess(t *testing.T) {
	store := lockTestStore(t)
	writeConfigFixture(t, store, "{}")
	bin := filepath.Join(store.configDirectory, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(bin, "ycy.exe")
	if err := os.WriteFile(exe, []byte("installed"), 0o700); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Dir(store.configDirectory)
	before := directoryDACL(t, parent)

	lock, err := store.acquireConfigLock()
	if err != nil {
		t.Fatal(err)
	}
	if got := directoryDACL(t, parent); got != before {
		t.Fatal("changed the shared parent DACL")
	}
	if string(readFixture(t, store.configPath())) != "{}" || string(readFixture(t, exe)) != "installed" {
		t.Fatal("changed existing configuration or executable")
	}
	if owner, ok := readConfigLockOwner(lock.path); !ok || owner.ID != lock.owner.ID {
		t.Fatal("cannot read newly created lock owner")
	}
	if err := lock.release(); err != nil {
		t.Fatal(err)
	}
	assertMissing(t, store.lockPath())
}

func directoryDACL(t *testing.T, path string) string {
	t.Helper()
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	return descriptor.String()
}

func TestConfigReadersShareDeleteAccess(t *testing.T) {
	store := lockTestStore(t)
	lock, err := store.acquireConfigLock()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.publishDocument(emptyDocument()); err != nil {
		t.Fatal(err)
	}
	// Windows checks sharing in both directions. Holding DELETE access makes
	// a reader that blocks lock removal or config replacement fail every time.
	for _, path := range []string{filepath.Join(lock.path, "owner.json"), store.configPath()} {
		name, err := windows.UTF16PtrFromString(path)
		if err != nil {
			t.Fatal(err)
		}
		handle, err := windows.CreateFile(name, windows.DELETE,
			windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
			nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer windows.CloseHandle(handle)
	}
	if owner, ok := readConfigLockOwner(lock.path); !ok || owner.ID != lock.owner.ID {
		t.Error("lock owner unreadable while another handle has DELETE access")
	}
	if _, exists, err := store.readDocument(); err != nil || !exists {
		t.Errorf("readDocument with DELETE access held: exists=%t, err=%v", exists, err)
	}
}
