package token

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/cmpl"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/cmd/output"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
)

var ListModelsCmd = base.ListCmd[*hcloud.InferenceTokenModel, schema.InferenceTokenModel]{
	ResourceNamePlural: "Inference Token Models",
	JSONKeyGetByName:   "models",
	DefaultColumns:     []string{"id", "name", "units", "usage_type", "amount", "consumption_net", "consumption_gross", "request_limit"},
	SortOption:         nil, // Inference Models do not support sorting

	ValidArgsFunction: func(client hcapi2.Client) cobra.CompletionFunc {
		return cmpl.SuggestCandidatesF(client.InferenceToken().Names)
	},

	PositionalArgumentOverride: []string{"token"},
	UseOverride:                "list-models",

	FetchWithArgs: func(s state.State, _ *pflag.FlagSet, listOpts hcloud.ListOpts, _ []string, args []string) ([]*hcloud.InferenceTokenModel, error) {
		tokenIDOrName := args[0]

		token, _, err := s.Client().InferenceToken().Get(s, tokenIDOrName)
		if err != nil {
			return nil, err
		}
		if token == nil {
			return nil, fmt.Errorf("Inference Token not found: %s", tokenIDOrName)
		}

		opts := hcloud.InferenceTokenModelListOpts{ListOpts: listOpts}
		models, err := s.Client().InferenceToken().AllModelsWithOpts(s, token, opts)
		return models, err
	},

	OutputTable: func(t *output.Table[*hcloud.InferenceTokenModel], client hcapi2.Client) {
		// we fetch the currency lazily, because OutputTable() is called on every hcloud invocation
		currency := sync.OnceValue(func() string {
			pricing, _, _ := client.Pricing().Get(context.Background())
			return pricing.Currency
		})
		usage := newUsageTable(currency)

		t.
			AddAllowedFields(&hcloud.InferenceTokenModel{}).
			AddFieldFn("units", usage.field(colUnits)).
			AddFieldFn("usage_type", usage.field(colUsageType)).
			AddFieldFn("amount", usage.field(colAmount)).
			AddFieldFn("consumption_net", usage.field(colConsumptionNet)).
			AddFieldFn("consumption_gross", usage.field(colConsumptionGross)).
			AddFieldFn("tasks", func(model *hcloud.InferenceTokenModel) string {
				return util.NA(strings.Join(model.Tasks, ","))
			}).
			AddFieldFn("request_limit", func(model *hcloud.InferenceTokenModel) string {
				return fmt.Sprintf("%d/min", model.RequestLimit)
			}).
			AddFieldFn("context_size", func(model *hcloud.InferenceTokenModel) string {
				if model.ContextSize == nil {
					return "-"
				}
				return strconv.FormatInt(*model.ContextSize, 10)
			}).
			AddFieldFn("quantization", func(model *hcloud.InferenceTokenModel) string {
				if model.Quantization == nil {
					return "-"
				}
				return *model.Quantization
			}).
			AddFieldFn("parameter_size", func(model *hcloud.InferenceTokenModel) string {
				if model.ParameterSize == nil {
					return "-"
				}
				return *model.ParameterSize
			}).
			AddFieldFn("deprecated", func(model *hcloud.InferenceTokenModel) string {
				if !model.IsDeprecated() {
					return "-"
				}
				return util.Datetime(model.UnavailableAfter())
			})
	},

	Schema:    hcloud.SchemaFromInferenceTokenModel,
	Configure: experimental.Inference,
}
