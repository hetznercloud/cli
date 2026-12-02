package token

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var UpdateCmd = base.UpdateCmd[*hcloud.InferenceToken]{
	ResourceNameSingular: "Inference Token",
	ShortDescription:     "Update an Inference Token",
	NameSuggestions:      func(c hcapi2.Client) func() []string { return c.InferenceToken().Names },
	Fetch: func(s state.State, _ *cobra.Command, idOrName string) (*hcloud.InferenceToken, *hcloud.Response, error) {
		return s.Client().InferenceToken().Get(s, idOrName)
	},
	DefineFlags: func(cmd *cobra.Command) {
		cmd.Flags().String("name", "", "Name of the Inference Token")
		cmd.Flags().String("cost-cap", "", "Monthly cost cap of the Inference Token (excl. VAT)")
		cmd.MarkFlagsOneRequired("name", "cost-cap")
	},
	Update: func(s state.State, cmd *cobra.Command, token *hcloud.InferenceToken, flags map[string]pflag.Value) error {
		var updOpts hcloud.InferenceTokenUpdateOpts

		if cmd.Flags().Changed("name") {
			updOpts.Name = flags["name"].String()
		}

		if cmd.Flags().Changed("cost-cap") {
			updOpts.CostCap = &hcloud.InferenceTokenOptsCostCap{
				Net: flags["cost-cap"].String(),
			}
		}

		_, _, err := s.Client().InferenceToken().Update(s, token, updOpts)
		if err != nil {
			return err
		}
		return nil
	},
	Configure: experimental.Inference,
}
