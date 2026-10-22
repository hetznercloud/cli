package model

import (
	"strconv"
	"strings"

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

var ListCmd = base.ListCmd[*hcloud.InferenceModel, schema.InferenceModel]{
	ResourceNamePlural: "Inference Models",
	JSONKeyGetByName:   "inference_models",
	DefaultColumns:     []string{"id", "name", "tasks", "context_size", "parameter_size", "quantization", "deprecated"},
	SortOption:         nil, // Inference Models do not support sorting

	Fetch: func(s state.State, _ *pflag.FlagSet, listOpts hcloud.ListOpts, _ []string) ([]*hcloud.InferenceModel, error) {
		opts := hcloud.InferenceModelListOpts{ListOpts: listOpts}
		return s.Client().InferenceModel().AllWithOpts(s, opts)
	},

	OutputTable: func(t *output.Table[*hcloud.InferenceModel], _ hcapi2.Client) {
		t.
			AddAllowedFields(&hcloud.InferenceModel{}).
			AddFieldFn("tasks", func(model *hcloud.InferenceModel) string {
				return util.NA(strings.Join(model.Tasks, ","))
			}).
			AddFieldFn("context_size", func(model *hcloud.InferenceModel) string {
				if model.ContextSize == nil {
					return "-"
				}
				return strconv.FormatInt(*model.ContextSize, 10)
			}).
			AddFieldFn("quantization", func(model *hcloud.InferenceModel) string {
				if model.Quantization == nil {
					return "-"
				}
				return *model.Quantization
			}).
			AddFieldFn("parameter_size", func(model *hcloud.InferenceModel) string {
				if model.ParameterSize == nil {
					return "-"
				}
				return *model.ParameterSize
			}).
			AddFieldFn("deprecated", func(model *hcloud.InferenceModel) string {
				if !model.IsDeprecated() {
					return "-"
				}
				return util.Datetime(model.UnavailableAfter())
			})
	},

	Schema:    hcloud.SchemaFromInferenceModel,
	Configure: experimental.Inference,
}
