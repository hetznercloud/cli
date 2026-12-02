package tokentype

import (
	"context"
	"sync"

	"github.com/spf13/pflag"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/cmd/output"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
)

var ListCmd = base.ListCmd[*hcloud.InferenceTokenType, schema.InferenceTokenType]{
	ResourceNamePlural: "Inference Token Types",
	JSONKeyGetByName:   "inference_token_types",
	DefaultColumns:     []string{"id", "name", "kind", "description", "available", "price_monthly_gross", "deprecated"},
	SortOption:         nil, // Inference Token Types do not support sorting

	Fetch: func(s state.State, _ *pflag.FlagSet, listOpts hcloud.ListOpts, _ []string) ([]*hcloud.InferenceTokenType, error) {
		opts := hcloud.InferenceTokenTypeListOpts{ListOpts: listOpts}
		return s.Client().InferenceTokenType().AllWithOpts(s, opts)
	},

	OutputTable: func(t *output.Table[*hcloud.InferenceTokenType], client hcapi2.Client) {
		// we fetch the currency lazily, because OutputTable() is called on every hcloud invocation
		currency := sync.OnceValue(func() string {
			pricing, _, _ := client.Pricing().Get(context.Background())
			return pricing.Currency
		})

		t.
			AddAllowedFields(&hcloud.InferenceTokenType{}).
			AddFieldFn("price_hourly_gross", func(tokenType *hcloud.InferenceTokenType) string {
				if tokenType.Kind == hcloud.InferenceTokenKindUsageBased {
					return "-"
				}

				tokenType.Prices.Hourly.Currency = currency()
				return util.GrossPrice(tokenType.Prices.Hourly)
			}).
			AddFieldFn("price_hourly_net", func(tokenType *hcloud.InferenceTokenType) string {
				if tokenType.Kind == hcloud.InferenceTokenKindUsageBased {
					return "-"
				}

				tokenType.Prices.Hourly.Currency = currency()
				return util.NetPrice(tokenType.Prices.Hourly)
			}).
			AddFieldFn("price_monthly_gross", func(tokenType *hcloud.InferenceTokenType) string {
				if tokenType.Kind == hcloud.InferenceTokenKindUsageBased {
					return "-"
				}

				tokenType.Prices.Monthly.Currency = currency()
				return util.GrossPrice(tokenType.Prices.Monthly)
			}).
			AddFieldFn("price_monthly_net", func(tokenType *hcloud.InferenceTokenType) string {
				if tokenType.Kind == hcloud.InferenceTokenKindUsageBased {
					return "-"
				}

				tokenType.Prices.Monthly.Currency = currency()
				return util.NetPrice(tokenType.Prices.Monthly)
			}).
			AddFieldFn("deprecated", func(tokenType *hcloud.InferenceTokenType) string {
				if !tokenType.IsDeprecated() {
					return "-"
				}
				return util.Datetime(tokenType.UnavailableAfter())
			})
	},

	Schema:    hcloud.SchemaFromInferenceTokenType,
	Configure: experimental.Inference,
}
