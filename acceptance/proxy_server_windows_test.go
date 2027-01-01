//go:build acceptance && windows

package acceptance

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/hackycy/hackycy-cli/internal/windowsacl"
	"golang.org/x/sys/windows"
)

func TestProxyServerWindowsPermissionsAndLock(t *testing.T) {
	binary, dir, env := proxyFixture(t)
	state := filepath.Join(dir, "state")
	if err := os.Mkdir(state, 0700); err != nil {
		t.Fatal(err)
	}
	args := []string{"proxy", "server", "--state-dir", state, "-a", "0.0.0.0", "-p", "0"}
	broadProxyDACL(t, state)
	rejectProxyServer(t, binary, dir, env, "state directory", args...)
	if err := windowsacl.EnsurePrivateDirectory(state); err != nil {
		t.Fatal(err)
	}
	https := filepath.Join(state, "https")
	caddyTestCertificate(t, https, nil, []net.IP{net.IPv4(127, 0, 0, 1)})
	key := filepath.Join(https, "key.pem")
	broadProxyDACL(t, key)
	rejectProxyServer(t, binary, dir, env, "HTTPS", args...)
	if err := windowsacl.RestrictPrivatePath(key); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		process := startDiffStandalone(t, binary, dir, env, args...)
		proxyStartup(t, process)
		rejectProxyServer(t, binary, dir, env, "state directory already in use", args...)
		if err := process.command.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		if err := waitForDiffProcess(t, process); exitCode(err) < 1 {
			t.Fatalf("expected forced exit, got %v", err)
		}
	}
}

// Only used on disposable fixtures, never on operator-provided files.
func broadProxyDACL(t *testing.T, path string) {
	t.Helper()
	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;WD)")
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, err := descriptor.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, dacl, nil); err != nil {
		t.Fatal(err)
	}
}

func checkControlPermissions(t *testing.T, dir string, files ...string) {
	t.Helper()
	mustStore(t, windowsacl.VerifyPrivateDirectory(dir))
	for _, file := range files {
		mustStore(t, windowsacl.VerifyPrivatePath(filepath.Join(dir, file)))
	}
}
