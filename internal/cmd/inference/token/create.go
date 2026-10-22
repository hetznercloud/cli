package token

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/cmpl"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

type createResult struct {
	Token *hcloud.InferenceToken
	Key   string
}

var CreateCmd = base.CreateCmd[*createResult]{
	BaseCobraCommand: func(client hcapi2.Client) *cobra.Command {
		cmd := &cobra.Command{
			Use:   "create [options] --name <name> --type <type>",
			Short: "Create an Inference Token",
		}

		cmd.Flags().String("name", "", "Name of the Inference Token (required)")
		_ = cmd.MarkFlagRequired("name")

		cmd.Flags().String("type", "", "ID or name of the Inference Token's Type")
		_ = cmd.RegisterFlagCompletionFunc("type", cmpl.SuggestCandidatesF(client.InferenceTokenType().Names))
		_ = cmd.MarkFlagRequired("type")

		cmd.Flags().String("cost-cap", "", "Monthly cost cap of the Inference Token (excl. VAT)")

		cmd.Flags().StringToString("label", nil, "User-defined labels ('key=value') (can be specified multiple times)")
		return cmd
	},
	Run: func(s state.State, cmd *cobra.Command, _ []string) (*createResult, any, error) {
		name, _ := cmd.Flags().GetString("name")
		tokenTypeStr, _ := cmd.Flags().GetString("type")
		costCap, _ := cmd.Flags().GetString("cost-cap")
		labels, _ := cmd.Flags().GetStringToString("label")

		tokenType, _, err := s.Client().InferenceTokenType().Get(s, tokenTypeStr)
		if err != nil {
			return nil, nil, err
		}
		if tokenType == nil {
			return nil, nil, fmt.Errorf("Inference Token Type not found: %s", tokenTypeStr)
		}

		opts := hcloud.InferenceTokenCreateOpts{
			Name:               name,
			Labels:             labels,
			InferenceTokenType: tokenType,
		}

		if cmd.Flags().Changed("cost-cap") {
			opts.CostCap = &hcloud.InferenceTokenOptsCostCap{
				Net: costCap,
			}
		}

		result, _, err := s.Client().InferenceToken().Create(s, opts)
		if err != nil {
			return nil, nil, err
		}

		token := result.InferenceToken
		cmd.Printf("Inference Token %d created\n", token.ID)

		return &createResult{
			Token: token,
			Key:   result.Key,
		}, map[string]any{
			"inference_token": hcloud.SchemaFromInferenceToken(token),
			"key":             result.Key,
		}, nil
	},

	PrintResource: func(_ state.State, cmd *cobra.Command, result *createResult) {
		cmd.Printf("Key: %s\n", result.Key)
		cmd.Println("Please note down this key, it will not be shown again.")
	},
	Configure: experimental.Inference,
}
