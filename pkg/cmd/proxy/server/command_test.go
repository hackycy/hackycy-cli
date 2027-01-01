package server_test

import (
	"net/netip"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hackycy/hackycy-cli/pkg/cmd/factory"
	"github.com/hackycy/hackycy-cli/pkg/cmd/proxy/server"
)

func TestServerOptions(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	root := filepath.Join(home, "custom-state")
	t.Setenv("XDG_STATE_HOME", root)
	t.Setenv("LOCALAPPDATA", root)
	if runtime.GOOS == "darwin" {
		root = filepath.Join(home, "Library", "Application Support")
	}
	for _, tc := range []struct {
		args []string
		want server.Input
	}{
		{[]string{}, server.Input{
			Management: netip.MustParseAddrPort("127.0.0.1:1206"), CaddyAdmin: "http://127.0.0.1:2019",
			StateDir:    filepath.Join(root, "ycy", "proxy", "server"),
			InstanceDir: filepath.Join(root, "ycy", "proxy", "instances"),
		}},
		{[]string{"-a", "::1", "-p", "0", "--agent-listen", "127.0.0.1:8443", "--state-dir", "state",
			"--instance-dir", "local", "--caddy-admin", "http://[::1]:2019"}, server.Input{
			Management: netip.MustParseAddrPort("[::1]:0"), AgentListen: netip.MustParseAddrPort("127.0.0.1:8443"),
			StateDir: "state", InstanceDir: "local", CaddyAdmin: "http://[::1]:2019",
		}},
	} {
		var got *server.Options
		cmd := server.NewCmdServer(factory.New(factory.Options{}), func(options *server.Options) error {
			got = options
			return nil
		})
		cmd.SetArgs(tc.args)
		if err := cmd.ExecuteContext(t.Context()); err != nil {
			t.Fatal(err)
		}
		if got == nil || got.Context != t.Context() || got.Terminal == nil || got.Now == nil || got.Input != tc.want {
			t.Fatalf("%q: got %+v, want %+v", tc.args, got, tc.want)
		}
	}
}

func TestInvalidEndpointsNeverReachServer(t *testing.T) {
	for _, args := range [][]string{
		{"--port", "-1"}, {"--port", "65536"}, {"--address", "https://secret.test"},
		{"--agent-listen="}, {"--agent-listen", "127.0.0.1:secret"},
		{"--caddy-admin", "http://192.0.2.1:2019"}, {"--caddy-admin", "http://[::]:2019"},
		{"--caddy-admin", "http://secret@127.0.0.1:2019"},
		{"--caddy-admin", "http://127.0.0.1:2019/?token=secret"},
		{"--caddy-admin", "http://localhost.secret:2019"},
		{"--caddy-admin", "unix://secret/tmp/admin.sock"},
	} {
		cmd := server.NewCmdServer(factory.New(factory.Options{}), func(*server.Options) error {
			t.Fatalf("accepted %q", args)
			return nil
		})
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs(args)
		if err := cmd.ExecuteContext(t.Context()); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatalf("%q: expected a safe error, got %v", args, err)
		}
	}
}
