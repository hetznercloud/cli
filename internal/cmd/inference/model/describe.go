package model

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var DescribeCmd = base.DescribeCmd[*hcloud.InferenceModel]{
	ResourceNameSingular: "Inference Model",
	ShortDescription:     "Describe an Inference Model",
	NameSuggestions:      func(c hcapi2.Client) func() []string { return c.InferenceModel().Names },
	Fetch: func(s state.State, _ *cobra.Command, idOrName string) (*hcloud.InferenceModel, any, error) {
		model, _, err := s.Client().InferenceModel().Get(s, idOrName)
		if err != nil {
			return nil, nil, err
		}
		return model, hcloud.SchemaFromInferenceModel(model), nil
	},
	PrintText: func(s state.State, _ *cobra.Command, out io.Writer, model *hcloud.InferenceModel) error {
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

		if model.ParameterSize == nil {
			fmt.Fprintf(out, "Parameter Size:\t-\n")
		} else {
			fmt.Fprintf(out, "Parameter Size:\t%s\n", *model.ParameterSize)
		}

		if model.Quantization == nil {
			fmt.Fprintf(out, "Quantization:\t-\n")
		} else {
			fmt.Fprintf(out, "Quantization:\t%s\n", *model.Quantization)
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

		pricing, _, err := s.Client().Pricing().Get(s)
		if err != nil {
			return err
		}

		p, currency := model.Prices, pricing.Currency
		fmt.Fprintln(out)
		fmt.Fprintf(out, "Prices:\n")
		if p.Unbatched.Cached != nil || p.Unbatched.Input != nil || p.Unbatched.Output != nil || p.Unbatched.Hours != nil {
			fmt.Fprintf(out, "  Unbatched:\n")
			printInferencePrice(out, p.Unbatched.Cached, "Cached (1M)", currency)
			printInferencePrice(out, p.Unbatched.Input, "Input (1M)", currency)
			printInferencePrice(out, p.Unbatched.Output, "Output (1M)", currency)
			printInferencePrice(out, p.Unbatched.Hours, "Hours (1h)", currency)
		}
		if p.Batched.Cached != nil || p.Batched.Input != nil || p.Batched.Output != nil || p.Batched.Hours != nil {
			fmt.Fprintf(out, "  Batched:\n")
			printInferencePrice(out, p.Batched.Cached, "Cached (1M)", currency)
			printInferencePrice(out, p.Batched.Input, "Input (1M)", currency)
			printInferencePrice(out, p.Batched.Output, "Output (1M)", currency)
			printInferencePrice(out, p.Batched.Hours, "Hours (1h)", currency)
		}

		if deprecationText := util.DescribeDeprecation(model); deprecationText != "" {
			fmt.Fprintln(out)
			fmt.Fprint(out, deprecationText)
		}
		return nil
	},
	Configure: experimental.Inference,
}

func printInferencePrice(out io.Writer, price *hcloud.Price, label, currency string) {
	const indent = "    "
	if price != nil {
		price.Currency = currency
		fmt.Fprintf(out, "%s%s:\t%s\n", indent, label, util.GrossPrice(*price))
	}
}
