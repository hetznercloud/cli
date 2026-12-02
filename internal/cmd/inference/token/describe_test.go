package token_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/hetznercloud/cli/internal/cmd/inference/token"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/testutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestDescribe(t *testing.T) {
	time.Local = time.UTC

	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := token.DescribeCmd.CobraCommand(fx.State())
	fx.ExpectEnsureToken()

	token := &hcloud.InferenceToken{
		ID:   7,
		Name: "prod-chatbot",
		Labels: map[string]string{
			"environment":    "prod",
			"example.com/my": "label",
			"just-a-key":     "",
		},
		InferenceTokenType: &hcloud.InferenceTokenType{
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
		},
		KeyPrefix: "hit_a1b2c3d4",
		CostCap: &hcloud.Price{
			Net:   "1.0000",
			Gross: "1.1900",
		},
		Usage: hcloud.Price{
			Net:   "1.0000",
			Gross: "1.1900",
		},
		Created: time.Date(2016, 1, 30, 23, 55, 0, 0, time.UTC),
	}

	fx.Client.InferenceTokenClient.EXPECT().
		Get(gomock.Any(), "test").
		Return(token, nil, nil)

	fx.Client.PricingClient.EXPECT().
		Get(gomock.Any()).
		Return(hcloud.Pricing{
			Currency: "EUR",
		}, nil, nil)

	out, errOut, err := fx.Run(cmd, []string{"test"})

	expOut := fmt.Sprintf(`ID:          7
Name:        prod-chatbot
Key Prefix:  hit_a1b2c3d4
Created:     %s (%s)

Usage:     € 1.0000  (excl. VAT)
Cost Cap:  € 1.0000  (excl. VAT)

Token Type:
  ID:           1
  Name:         usage_based
  Kind:         usage_based
  Description:  Usage-based
  Available:    yes
  
  Prices:
    Hourly:   € 0.0327
    Monthly:  € 23.8007

Labels:
  environment:     prod
  example.com/my:  label
  just-a-key:      
`, util.Datetime(token.Created), humanize.Time(token.Created))

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
