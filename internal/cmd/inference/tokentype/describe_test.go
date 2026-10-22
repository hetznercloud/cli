package tokentype_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/hetznercloud/cli/internal/cmd/inference/tokentype"
	"github.com/hetznercloud/cli/internal/testutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestDescribe(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	time.Local = time.UTC

	cmd := tokentype.DescribeCmd.CobraCommand(fx.State())
	fx.ExpectEnsureToken()

	fx.Client.InferenceTokenTypeClient.EXPECT().
		Get(gomock.Any(), "usage_based").
		Return(&hcloud.InferenceTokenType{
			ID:          1,
			Name:        "usage_based",
			Kind:        hcloud.InferenceTokenKindUsageBased,
			Description: "Usage-based",
			Available:   true,
			Prices: &hcloud.InferenceTokenTypePrices{
				Hourly: hcloud.Price{
					Net:   "0.0274",
					Gross: "0.0327",
				},
				Monthly: hcloud.Price{
					Net:   "20.0006",
					Gross: "23.8007",
				},
			},
		}, nil, nil)

	fx.Client.PricingClient.EXPECT().
		Get(gomock.Any()).
		Return(hcloud.Pricing{
			Currency: "EUR",
		}, nil, nil)

	out, errOut, err := fx.Run(cmd, []string{"usage_based"})

	expOut := `ID:           1
Name:         usage_based
Kind:         usage_based
Description:  Usage-based
Available:    yes

Prices:
  Hourly:   € 0.0327
  Monthly:  € 23.8007
`

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
