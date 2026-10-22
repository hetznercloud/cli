package inference

import (
	"github.com/spf13/cobra"

	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/cmd/inference/model"
	"github.com/hetznercloud/cli/internal/cmd/inference/token"
	"github.com/hetznercloud/cli/internal/cmd/inference/tokentype"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/state"
)

func NewCommand(s state.State) *cobra.Command {
	cmd := &cobra.Command{
		Use:                   "inference",
		Short:                 "Manage Inference",
		Args:                  util.Validate,
		TraverseChildren:      true,
		DisableFlagsInUseLine: true,
	}
	cmd.AddCommand(
		model.NewCommand(s),
		token.NewCommand(s),
		tokentype.NewCommand(s),
	)
	return experimental.Inference(s, cmd)
}
