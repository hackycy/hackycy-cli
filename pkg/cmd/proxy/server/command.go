// Package server runs the foreground proxy control plane.
package server

import (
	"context"
	"errors"
	"net/netip"
	"path/filepath"
	"strconv"
	"time"

	"github.com/hackycy/hackycy-cli/internal/logging"
	"github.com/hackycy/hackycy-cli/internal/sevenzipruntime"
	"github.com/hackycy/hackycy-cli/internal/terminal"
	"github.com/hackycy/hackycy-cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

type Input struct {
	Management  netip.AddrPort
	StateDir    string
	InstanceDir string
	CaddyAdmin  string
	AgentListen netip.AddrPort
	ResetAdmin  string
}

type Options struct {
	Context  context.Context
	Input    Input
	Terminal *terminal.Runtime
	Logger   logging.Logger
	Now      func() time.Time
}

func NewCmdServer(factory *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	if runF == nil {
		runF = runServer
	}
	var input Input
	var address, port, agent string
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Run the proxy control plane in the foreground",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if factory == nil || factory.Terminal == nil || factory.Logging == nil || factory.Now == nil {
				return errors.New("proxy server Factory is incomplete")
			}
			if cmd.Flags().Changed("reset-admin") && input.ResetAdmin == "" {
				return errors.New("--reset-admin requires a username")
			}
			parsed, err := strconv.ParseUint(port, 10, 16)
			if err != nil {
				return errors.New("--port must be between 0 and 65535")
			}
			if err := input.parseEndpoints(address, uint16(parsed), agent, cmd.Flags().Changed("agent-listen")); err != nil {
				return err
			}
			if input.StateDir == "" || input.InstanceDir == "" {
				root, err := sevenzipruntime.StateRoot()
				if err != nil {
					return errors.New("could not resolve proxy state directory")
				}
				if input.StateDir == "" {
					input.StateDir = filepath.Join(root, "ycy", "proxy", "server")
				}
				if input.InstanceDir == "" {
					input.InstanceDir = filepath.Join(root, "ycy", "proxy", "instances")
				}
			}
			return runF(&Options{
				Context: cmd.Context(), Input: input, Terminal: factory.Terminal,
				Logger: factory.Logging.Logger("proxy server"), Now: factory.Now,
			})
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&address, "address", "a", "127.0.0.1", "Management bind address (default 127.0.0.1, HTTPS required off loopback)")
	flags.StringVarP(&port, "port", "p", "1206", "Management port (default 1206, 0 selects a free port)")
	flags.StringVar(&input.ResetAdmin, "reset-admin", "", "Reset an existing administrator on a local terminal and exit")
	flags.StringVar(&input.StateDir, "state-dir", "", "Server state directory")
	flags.StringVar(&input.InstanceDir, "instance-dir", "", "Local Caddy instance directory")
	flags.StringVar(&input.CaddyAdmin, "caddy-admin", "http://127.0.0.1:2019", "Caddy admin loopback URL or private unix:///path")
	flags.StringVar(&agent, "agent-listen", "", "Enable a separate Agent mTLS listener at IP:port")
	return cmd
}
