// Package proxy registers the proxy command group.
package proxy

import (
	"github.com/hackycy/hackycy-cli/pkg/cmd/proxy/server"
	"github.com/hackycy/hackycy-cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

func NewCmdProxy(factory *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "proxy",
		Short: "Manage the proxy control plane",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := cmd.Help(); err != nil {
				return err
			}
			return helpRequested{}
		},
	}
	cmd.AddCommand(server.NewCmdServer(factory, nil))
	return cmd
}

type helpRequested struct{}

func (helpRequested) Error() string { return "proxy help requested" }
func (helpRequested) ExitCode() int { return 1 }
