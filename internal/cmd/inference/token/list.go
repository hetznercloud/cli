package token

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/cmpl"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/cmd/output"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/cli/internal/state/config"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
)

var ListCmd = base.ListCmd[*hcloud.InferenceToken, schema.InferenceToken]{
	ResourceNamePlural: "Inference Tokens",
	JSONKeyGetByName:   "inference_tokens",
	DefaultColumns:     []string{"id", "name", "key_prefix", "token_type", "usage_gross", "cost_cap", "age"},
	SortOption:         config.OptionSortInferenceToken,
	SortFields:         []string{"id", "name", "created"},

	AdditionalFlags: func(cmd *cobra.Command, client hcapi2.Client) {
		cmd.Flags().String("type", "", "List only Inference Tokens with this Type")
		_ = cmd.RegisterFlagCompletionFunc("type", cmpl.SuggestCandidatesF(client.InferenceTokenType().Names))
	},

	Fetch: func(s state.State, flags *pflag.FlagSet, listOpts hcloud.ListOpts, sorts []string) ([]*hcloud.InferenceToken, error) {
		tokenTypeStr, _ := flags.GetString("type")

		opts := hcloud.InferenceTokenListOpts{ListOpts: listOpts}
		if len(sorts) > 0 {
			opts.Sort = sorts
		}
		if flags.Changed("type") {
			tokenType, _, err := s.Client().InferenceTokenType().Get(s, tokenTypeStr)
			if err != nil {
				return nil, err
			}
			if tokenType == nil {
				return nil, fmt.Errorf("Inference Token Type not found: %s", tokenTypeStr)
			}
			opts.InferenceTokenType = tokenType
		}
		return s.Client().InferenceToken().AllWithOpts(s, opts)
	},

	OutputTable: func(t *output.Table[*hcloud.InferenceToken], client hcapi2.Client) {
		// we fetch the currency lazily, because OutputTable() is called on every hcloud invocation
		currency := sync.OnceValue(func() string {
			pricing, _, _ := client.Pricing().Get(context.Background())
			return pricing.Currency
		})

		t.
			AddAllowedFields(&hcloud.InferenceToken{}).
			AddFieldFn("key_prefix", func(token *hcloud.InferenceToken) string {
				return token.KeyPrefix
			}).
			AddFieldFn("token_type", func(token *hcloud.InferenceToken) string {
				if token.InferenceTokenType == nil {
					return "-"
				}
				return token.InferenceTokenType.Name
			}).
			AddFieldFn("usage_gross", func(token *hcloud.InferenceToken) string {
				if token.InferenceTokenType == nil || token.InferenceTokenType.Kind == hcloud.InferenceTokenKindSubscription {
					return "-"
				}
				token.Usage.Currency = currency()
				return util.GrossPrice(token.Usage)
			}).
			AddFieldFn("usage_net", func(token *hcloud.InferenceToken) string {
				if token.InferenceTokenType.Kind == hcloud.InferenceTokenKindSubscription {
					return "-"
				}
				token.Usage.Currency = currency()
				return util.NetPrice(token.Usage)
			}).
			AddFieldFn("cost_cap", func(token *hcloud.InferenceToken) string {
				if token.CostCap == nil {
					return "-"
				}

				token.CostCap.Currency = currency()
				return util.NetPrice(*token.CostCap)
			}).
			AddFieldFn("labels", func(token *hcloud.InferenceToken) string {
				return util.LabelsToString(token.Labels)
			}).
			AddFieldFn("created", func(token *hcloud.InferenceToken) string {
				return util.Datetime(token.Created)
			}).
			AddFieldFn("age", func(token *hcloud.InferenceToken) string {
				return util.Age(token.Created, time.Now())
			})
	},

	Schema:    hcloud.SchemaFromInferenceToken,
	Configure: experimental.Inference,
}
