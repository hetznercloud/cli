package tokentype

import (
	"github.com/spf13/cobra"

	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/state"
)

func NewCommand(s state.State) *cobra.Command {
	cmd := &cobra.Command{
		Use:                   "token-type",
		Aliases:               []string{"token-types"},
		Short:                 "View Token Types",
		Args:                  util.Validate,
		TraverseChildren:      true,
		DisableFlagsInUseLine: true,
	}
	cmd.AddCommand(
		DescribeCmd.CobraCommand(s),
		ListCmd.CobraCommand(s),
	)
	return experimental.Inference(s, cmd)
}
