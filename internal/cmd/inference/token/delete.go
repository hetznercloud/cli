package token

import (
	"github.com/spf13/cobra"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var DeleteCmd = base.DeleteCmd[*hcloud.InferenceToken]{
	ResourceNameSingular: "Inference Token",
	ResourceNamePlural:   "Inference Tokens",
	ShortDescription:     "Delete an Inference Token",
	NameSuggestions:      func(c hcapi2.Client) func() []string { return c.InferenceToken().Names },
	Fetch: func(s state.State, _ *cobra.Command, idOrName string) (*hcloud.InferenceToken, *hcloud.Response, error) {
		return s.Client().InferenceToken().Get(s, idOrName)
	},
	Delete: func(s state.State, _ *cobra.Command, token *hcloud.InferenceToken) ([]*hcloud.Action, error) {
		_, err := s.Client().InferenceToken().Delete(s, token)
		return nil, err
	},
	Configure: experimental.Inference,
}
