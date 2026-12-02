package token

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/cmpl"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var DescribeModelCmd = base.DescribeCmd[*hcloud.InferenceTokenModel]{
	ResourceNameSingular:       "Inference Token Model",
	ShortDescription:           "Describe an Inference Token Model",
	UseOverride:                "describe-model",
	PositionalArgumentOverride: []string{"token", "model"},
	ValidArgsFunction: func(c hcapi2.Client) []cobra.CompletionFunc {
		return []cobra.CompletionFunc{
			cmpl.SuggestCandidatesF(c.InferenceToken().Names),
			SuggestTokenModel(c),
		}
	},
	FetchWithArgs: func(s state.State, _ *cobra.Command, args []string) (*hcloud.InferenceTokenModel, any, error) {
		tokenIDOrName := args[0]
		modelNameOrID := args[1]

		var hasModelID bool
		modelID, err := strconv.ParseInt(modelNameOrID, 10, 64)
		if err == nil && modelID > 0 {
			hasModelID = true
		}

		token, _, err := s.Client().InferenceToken().Get(s, tokenIDOrName)
		if err != nil {
			return nil, nil, err
		}
		if token == nil {
			return nil, nil, fmt.Errorf("Inference Token not found: %s", tokenIDOrName)
		}

		models, err := s.Client().InferenceToken().AllModels(s, token)
		if err != nil {
			return nil, nil, err
		}

		for _, model := range models {
			if hasModelID && model.ID == modelID {
				return model, hcloud.SchemaFromInferenceTokenModel(model), nil
			}
			if model.Name == modelNameOrID {
				return model, hcloud.SchemaFromInferenceTokenModel(model), nil
			}
		}

		return nil, nil, fmt.Errorf("Inference Token Model not found: %s", modelNameOrID)
	},
	PrintText: func(s state.State, _ *cobra.Command, out io.Writer, model *hcloud.InferenceTokenModel) error {
		pricing, _, err := s.Client().Pricing().Get(s)
		if err != nil {
			return err
		}

		fmt.Fprintf(out, "ID:\t%d\n", model.ID)
		fmt.Fprintf(out, "Name:\t%s\n", model.Name)
		fmt.Fprintf(out, "Description:\t%s\n", model.Description)

		if model.Category == "" {
			fmt.Fprintf(out, "Category:\t-\n")
		} else {
			fmt.Fprintf(out, "Category:\t%s\n", model.Category)
		}

		if model.ContextSize == nil {
			fmt.Fprintf(out, "Context Size:\t-\n")
		} else {
			fmt.Fprintf(out, "Context Size:\t%d\n", *model.ContextSize)
		}

		fmt.Fprintf(out, "Request Limit:\t%s\n", fmt.Sprintf("%d/min", model.RequestLimit))

		fmt.Fprintf(out, "Quantization:\t")
		if model.Quantization == nil {
			fmt.Fprintln(out, "-")
		} else {
			fmt.Fprintf(out, "%s\n", *model.Quantization)
		}

		fmt.Fprintf(out, "Parameter Size:\t")
		if model.ParameterSize == nil {
			fmt.Fprintln(out, "-")
		} else {
			fmt.Fprintf(out, "%s\n", *model.ParameterSize)
		}

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Tasks:\n")
		if len(model.Tasks) == 0 {
			fmt.Fprintf(out, "  No Tasks\n")
		} else {
			for _, task := range model.Tasks {
				fmt.Fprintf(out, "  - %s\n", task)
			}
		}

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Usages:\n")
		if model.Usages.Unbatched.Cached != nil || model.Usages.Unbatched.Input != nil ||
			model.Usages.Unbatched.Output != nil || model.Usages.Unbatched.Hours != nil {
			unbatched := []labeledUsage{
				{"Cached", model.Usages.Unbatched.Cached, unitTokens},
				{"Input", model.Usages.Unbatched.Input, unitTokens},
				{"Output", model.Usages.Unbatched.Output, unitTokens},
				{"Hours", model.Usages.Unbatched.Hours, unitHours},
			}
			fmt.Fprintf(out, "  Unbatched:\n")
			for _, usage := range unbatched {
				if descText := describeInferenceTokenModelUsage(s, usage.usage, usage.label, pricing.Currency, usage.unit); descText != "" {
					fmt.Fprintln(out, descText)
				}
			}
		}
		if model.Usages.Batched.Cached != nil || model.Usages.Batched.Input != nil ||
			model.Usages.Batched.Output != nil || model.Usages.Batched.Hours != nil {
			batched := []labeledUsage{
				{"Cached", model.Usages.Batched.Cached, unitTokens},
				{"Input", model.Usages.Batched.Input, unitTokens},
				{"Output", model.Usages.Batched.Output, unitTokens},
				{"Hours", model.Usages.Batched.Hours, unitHours},
			}
			fmt.Fprintf(out, "  Batched:\n")
			for _, usage := range batched {
				if descText := describeInferenceTokenModelUsage(s, usage.usage, usage.label, pricing.Currency, usage.unit); descText != "" {
					fmt.Fprintln(out, descText)
				}
			}
		}

		if deprecationText := util.DescribeDeprecation(model); deprecationText != "" {
			fmt.Fprintln(out)
			fmt.Fprint(out, deprecationText)
		}
		return nil
	},
	Configure: experimental.Inference,
}

func describeInferenceTokenModelUsage(_ state.State, mu *hcloud.InferenceTokenModelUsage, label, currency string, unit usageUnit) string {
	var sb strings.Builder

	if mu != nil {
		mu.Usage.Currency = currency
		fmt.Fprintf(&sb, "    %s:\n", label)
		switch unit {
		case unitHours:
			fmt.Fprintf(&sb, "      Usage:\t%s %s\n", mu.Amount, unit)
		case unitTokens:
			fmt.Fprintf(&sb, "      Tokens:\t%s\n", mu.Amount)
		}
		fmt.Fprintf(&sb, "      Consumption Gross:\t%s\n", util.GrossPrice(mu.Usage))
		fmt.Fprintf(&sb, "      Consumption Net:\t%s", util.NetPrice(mu.Usage))
	}
	return sb.String()
}
