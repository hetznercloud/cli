package token

import (
	"fmt"
	"strconv"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var LabelCmds = base.LabelCmds[*hcloud.InferenceToken]{
	ResourceNameSingular:   "Inference Token",
	ShortDescriptionAdd:    "Add a label to an Inference Token",
	ShortDescriptionRemove: "Remove a label from an Inference Token",
	NameSuggestions:        func(c hcapi2.Client) func() []string { return c.InferenceToken().Names },
	LabelKeySuggestions:    func(c hcapi2.Client) func(idOrName string) []string { return c.InferenceToken().LabelKeys },
	Fetch: func(s state.State, idOrName string) (*hcloud.InferenceToken, error) {
		token, _, err := s.Client().InferenceToken().Get(s, idOrName)
		if err != nil {
			return nil, err
		}
		if token == nil {
			return nil, fmt.Errorf("Inference Token not found: %s", idOrName)
		}
		return token, nil
	},
	SetLabels: func(s state.State, token *hcloud.InferenceToken, labels map[string]string) error {
		opts := hcloud.InferenceTokenUpdateOpts{
			Labels: labels,
		}
		_, _, err := s.Client().InferenceToken().Update(s, token, opts)
		return err
	},
	GetLabels: func(token *hcloud.InferenceToken) map[string]string {
		return token.Labels
	},
	GetIDOrName: func(token *hcloud.InferenceToken) string {
		return strconv.FormatInt(token.ID, 10)
	},
	Configure: experimental.Inference,
}
