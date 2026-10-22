package token

import (
	"fmt"
	"io"

	"github.com/dustin/go-humanize"
	"github.com/spf13/cobra"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/experimental"
	"github.com/hetznercloud/cli/internal/cmd/inference/tokentype"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

var DescribeCmd = base.DescribeCmd[*hcloud.InferenceToken]{
	ResourceNameSingular: "Inference Token",
	ShortDescription:     "Describe an Inference Token",
	NameSuggestions:      func(c hcapi2.Client) func() []string { return c.InferenceToken().Names },
	Fetch: func(s state.State, _ *cobra.Command, idOrName string) (*hcloud.InferenceToken, any, error) {
		token, _, err := s.Client().InferenceToken().Get(s, idOrName)
		if err != nil {
			return nil, nil, err
		}
		return token, hcloud.SchemaFromInferenceToken(token), nil
	},
	PrintText: func(s state.State, _ *cobra.Command, out io.Writer, token *hcloud.InferenceToken) error {
		pricing, _, err := s.Client().Pricing().Get(s)
		if err != nil {
			return err
		}

		fmt.Fprintf(out, "ID:\t%d\n", token.ID)
		fmt.Fprintf(out, "Name:\t%s\n", token.Name)
		fmt.Fprintf(out, "Key Prefix:\t%s\n", token.KeyPrefix)
		fmt.Fprintf(out, "Created:\t%s (%s)\n", util.Datetime(token.Created), humanize.Time(token.Created))

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Usage:\t")
		if token.InferenceTokenType != nil && token.InferenceTokenType.Kind == hcloud.InferenceTokenKindSubscription {
			fmt.Fprintf(out, "Flatrate\n")
		} else {
			token.Usage.Currency = pricing.Currency
			fmt.Fprintf(out, "%s\t(excl. VAT)\n", util.NetPrice(token.Usage))
		}

		fmt.Fprintf(out, "Cost Cap:\t")
		if token.CostCap == nil {
			fmt.Fprintf(out, "No Cost Cap\n")
		} else {
			token.CostCap.Currency = pricing.Currency
			fmt.Fprintf(out, "%s\t(excl. VAT)\n", util.NetPrice(*token.CostCap))
		}

		fmt.Fprintln(out)
		fmt.Fprintf(out, "Token Type:\n")
		fmt.Fprint(out, util.PrefixLines(tokentype.DescribeInferenceTokenType(s, token.InferenceTokenType, pricing.Currency), "  "))

		fmt.Fprintln(out)
		util.DescribeLabels(out, token.Labels, "")
		return nil
	},
	Configure: experimental.Inference,
}
