package token

import (
	"github.com/spf13/cobra"

	"github.com/hetznercloud/cli/internal/cmd/cmpl"
	"github.com/hetznercloud/cli/internal/hcapi2"
)

func SuggestTokenModel(client hcapi2.Client) cobra.CompletionFunc {
	return cmpl.SuggestCandidatesCtx(func(cmd *cobra.Command, args []string) []string {
		if len(args) == 0 {
			return nil
		}

		token, _, err := client.InferenceToken().Get(cmd.Context(), args[0])
		if err != nil || token == nil {
			return nil
		}

		models, err := client.InferenceToken().AllModels(cmd.Context(), token)
		if err != nil {
			return nil
		}

		modelNames := make([]string, 0, len(models))
		for _, model := range models {
			modelNames = append(modelNames, model.Name)
		}
		return modelNames
	})
}
