//go:build acceptance && windows

package acceptance

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"

	"golang.org/x/sys/windows"
)

func tryLockStorageFile(file *os.File) (acquired bool, err error) {
	err = windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return false, nil
	}
	return err == nil, err
}

func setStorageMask(string) {} // Child files inherit the directory DACL.

func checkStoragePermissions(t *testing.T, dir string, files ...string) {
	t.Helper()
	mustStore(t, windowsacl.VerifyPrivateDirectory(dir))
	// Verify what SQLite and the OS actually created, without fixing up
	// the files first. The only grants must be inherited from the parent.
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	mustStore(t, err)
	want, err := windows.SecurityDescriptorFromString("D:AI(A;ID;FA;;;" + user.User.Sid.String() + ")(A;ID;FA;;;SY)(A;ID;FA;;;BA)")
	mustStore(t, err)
	for _, name := range files {
		path := filepath.Join(dir, name)
		got, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
		mustStore(t, err)
		if got.String() != want.String() {
			t.Fatalf("%s: unexpected inherited DACL", name)
		}
		t.Logf("%s inherited DACL verified for current user, SYSTEM and Administrators", name)
	}
}

func replaceStorageFile(t *testing.T, from, to string) {
	t.Helper()
	src, err := windows.UTF16PtrFromString(from)
	mustStore(t, err)
	dst, err := windows.UTF16PtrFromString(to)
	mustStore(t, err)
	mustStore(t, windows.MoveFileEx(src, dst, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH))
}

// This probe requests write-through on MoveFileEx. It does not test a
// separate directory flush or make any power-loss guarantee on Windows.
func syncStorageDir(*testing.T, string) {}
