//go:build acceptance && darwin

package acceptance

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Deny writes independently of owner mode, as on a read-only mount.
func TestProxyServerRequiresWritableInstanceDirectory(t *testing.T) {
	const sandbox = "/usr/bin/sandbox-exec"
	if _, err := os.Stat(sandbox); os.IsNotExist(err) {
		t.Skip("sandbox-exec unavailable")
	}
	binary, dir, env := proxyFixture(t)
	instances := filepath.Join(dir, "instances")
	if err := os.Mkdir(instances, 0700); err != nil {
		t.Fatal(err)
	}
	path, err := filepath.EvalSymlinks(instances)
	if err != nil {
		t.Fatal(err)
	}
	profile := fmt.Sprintf(`(version 1)(allow default)(deny file-write* (subpath %q))`, path)
	rejectProxyServer(t, sandbox, dir, env, "instance directory", "-p", profile, binary,
		"proxy", "server", "--instance-dir", instances, "-p", "0")
}
