package server_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hackycy/hackycy-cli/pkg/cmd/factory"
	"github.com/hackycy/hackycy-cli/pkg/cmd/proxy/server"
	"github.com/hackycy/hackycy-cli/pkg/cmdutil"
)

func executeServer(t *testing.T, out io.Writer, args ...string) (error, string) {
	t.Helper()
	var logs bytes.Buffer
	f := factory.New(factory.Options{IOStreams: cmdutil.IOStreams{Out: out, ErrOut: &logs}})
	cmd := server.NewCmdServer(f, nil)
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetArgs(args)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	err := cmd.ExecuteContext(ctx)
	return err, logs.String()
}

type brokenOutput struct{}

func (brokenOutput) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestStartupFailureReleasesServerResources(t *testing.T) {
	dir := t.TempDir()
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	address := occupied.Addr().String()
	_, port, _ := net.SplitHostPort(address)
	instances := filepath.Join(dir, "secret-instances")
	args := []string{"-p", port, "--state-dir", filepath.Join(dir, "secret-state"), "--instance-dir", instances}
	if err := os.WriteFile(instances, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err, _ := executeServer(t, io.Discard, args...); err == nil || !strings.Contains(err.Error(), "instance directory") || strings.Contains(err.Error(), "secret") {
		t.Fatalf("unusable instance directory: %v", err)
	}
	if err := os.Remove(instances); err != nil {
		t.Fatal(err)
	}
	if err, _ := executeServer(t, io.Discard, args...); err == nil || !strings.Contains(err.Error(), "listen") {
		t.Fatalf("occupied address: %v", err)
	}
	occupied.Close()
	for range 2 {
		err, logs := executeServer(t, brokenOutput{}, args...)
		if !errors.Is(err, io.ErrClosedPipe) || strings.Contains(logs, "started") {
			t.Fatalf("failed startup output: %v, logs %q", err, logs)
		}
	}
	reopened, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatalf("rebind after failed presentation: %v", err)
	}
	reopened.Close()
}
