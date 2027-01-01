//go:build acceptance && !windows

package acceptance

import (
	"net"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestProxyServerRefusesCertificatePipes(t *testing.T) {
	binary, dir, env := proxyFixture(t)
	state := filepath.Join(dir, "state")
	if err := os.Mkdir(state, 0700); err != nil {
		t.Fatal(err)
	}
	https := filepath.Join(state, "https")
	caddyTestCertificate(t, https, nil, []net.IP{net.IPv4(127, 0, 0, 1)})
	agent := filepath.Join(state, "agent")
	agentCertificates(t, agent)
	args := []string{"proxy", "server", "--state-dir", state, "--port", "0"}
	for _, tc := range []struct {
		file, flag, value, want string
	}{
		{filepath.Join(https, "cert.pem"), "--address", "0.0.0.0", "HTTPS"},
		{filepath.Join(agent, "ca.pem"), "--agent-listen", "127.0.0.1:0", "Agent mTLS"},
	} {
		if err := os.Remove(tc.file); err != nil {
			t.Fatal(err)
		}
		if err := unix.Mkfifo(tc.file, 0600); err != nil {
			t.Fatal(err)
		}
		rejectProxyServer(t, binary, dir, env, tc.want, append(args, tc.flag, tc.value)...)
	}
	process := startDiffStandalone(t, binary, dir, env, args...)
	proxyStartup(t, process)
	if err := process.command.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := waitForDiffProcess(t, process); err != nil {
		t.Fatal(err)
	}
}
