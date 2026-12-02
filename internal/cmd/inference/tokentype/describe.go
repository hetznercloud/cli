package tokentype

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var DescribeCmd = base.DescribeCmd[*hcloud.InferenceTokenType]{
	ResourceNameSingular: "Inference Token Type",
	ShortDescription:     "Describe an Inference Token Type",
	NameSuggestions:      func(c hcapi2.Client) func() []string { return c.InferenceTokenType().Names },
	Fetch: func(s state.State, _ *cobra.Command, idOrName string) (*hcloud.InferenceTokenType, any, error) {
		tt, _, err := s.Client().InferenceTokenType().Get(s, idOrName)
		if err != nil {
			return nil, nil, err
		}
		return tt, hcloud.SchemaFromInferenceTokenType(tt), nil
	},
	PrintText: func(s state.State, _ *cobra.Command, out io.Writer, tokenType *hcloud.InferenceTokenType) error {
		pricing, _, err := s.Client().Pricing().Get(s)
		if err != nil {
			return err
		}

		fmt.Fprint(out, DescribeInferenceTokenType(s, tokenType, pricing.Currency))
		return nil
	},
	Configure: experimental.Inference,
}

func DescribeInferenceTokenType(_ state.State, tt *hcloud.InferenceTokenType, currency string) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "ID:\t%d\n", tt.ID)
	fmt.Fprintf(&sb, "Name:\t%s\n", tt.Name)
	fmt.Fprintf(&sb, "Kind:\t%s\n", tt.Kind)
	fmt.Fprintf(&sb, "Description:\t%s\n", tt.Description)
	fmt.Fprintf(&sb, "Available:\t%s\n", util.YesNo(tt.Available))

	if deprecationText := util.DescribeDeprecation(tt); deprecationText != "" {
		fmt.Fprintln(&sb)
		fmt.Fprint(&sb, deprecationText)
	}

	if tt.Prices != nil {
		tt.Prices.Hourly.Currency = currency
		tt.Prices.Monthly.Currency = currency
		fmt.Fprintln(&sb)
		fmt.Fprintf(&sb, "Prices:\n")
		fmt.Fprintf(&sb, "  Hourly:\t%s\n", util.GrossPrice(tt.Prices.Hourly))
		fmt.Fprintf(&sb, "  Monthly:\t%s\n", util.GrossPrice(tt.Prices.Monthly))
	}

	return sb.String()
}
