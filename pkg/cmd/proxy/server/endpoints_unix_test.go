//go:build !windows

package server_test

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hackycy/hackycy-cli/pkg/cmd/factory"
	"github.com/hackycy/hackycy-cli/pkg/cmd/proxy/server"
)

func TestCaddyAdminRequiresProtectedUnixSocket(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	socket, err := net.Listen("unix", "admin.sock")
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	if err := os.WriteFile("file", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("admin.sock", "link"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name                string
		dirMode, socketMode os.FileMode
		allowed             bool
	}{
		{"admin.sock", 0700, 0600, true},
		{"admin.sock", 0700, 0666, false},
		{"admin.sock", 0777, 0600, false},
		{"file", 0700, 0600, false},
		{"link", 0700, 0600, false},
	} {
		if err := os.Chmod(".", tc.dirMode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod("admin.sock", tc.socketMode); err != nil {
			t.Fatal(err)
		}
		cmd := server.NewCmdServer(factory.New(factory.Options{}), func(*server.Options) error { return nil })
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs([]string{"--caddy-admin", "unix://" + filepath.Join(dir, tc.name)})
		if err := cmd.ExecuteContext(t.Context()); (err == nil) != tc.allowed {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
}

func TestStartupRejectsReadOnlyInstanceDirectory(t *testing.T) {
	dir := t.TempDir()
	instances := filepath.Join(dir, "instances")
	if err := os.Mkdir(instances, 0500); err != nil {
		t.Fatal(err)
	}
	err, _ := executeServer(t, brokenOutput{}, "--state-dir", filepath.Join(dir, "state"), "--instance-dir", instances, "-p", "0")
	if err == nil || !strings.Contains(err.Error(), "instance directory") {
		t.Fatalf("read-only instance directory: %v", err)
	}
}

func TestDirectoryAliasSharesStateLock(t *testing.T) {
	dir := t.TempDir()
	realState := filepath.Join(dir, "state")
	child := filepath.Join(realState, "https") // Pre-provisioned TLS directory in an otherwise fresh state.
	if err := os.MkdirAll(child, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(child, link); err != nil {
		t.Fatal(err)
	}
	alias := link + "/.."
	checkExclusiveState(t, alias, realState)
}
