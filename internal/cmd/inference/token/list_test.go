package token_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/hetznercloud/cli/internal/cmd/inference/token"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/testutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestList(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	time.Local = time.UTC

	cmd := token.ListCmd.CobraCommand(fx.State())

	tokens := []*hcloud.InferenceToken{
		{
			ID:   42,
			Name: "prod-chatbot",
			Labels: map[string]string{
				"env": "production",
			},
			InferenceTokenType: &hcloud.InferenceTokenType{
				ID:          1,
				Name:        "usage-based",
				Kind:        hcloud.InferenceTokenKindUsageBased,
				Description: "Usage-based token",
				Available:   true,
				Prices: &hcloud.InferenceTokenTypePrices{
					Hourly: hcloud.Price{
						Gross: "0.0000",
						Net:   "0.0000",
					},
					Monthly: hcloud.Price{
						Gross: "0.0000",
						Net:   "0.0000",
					},
				},
				DeprecatableResource: hcloud.DeprecatableResource{},
			},
			KeyPrefix: "hit_a1b2c3d4",
			CostCap: &hcloud.Price{
				Net:   "100.0000",
				Gross: "119.0000",
			},
			Usage: hcloud.Price{
				Net:   "5.5026",
				Gross: "6.5481",
			},
			Created: time.Date(2026, 9, 14, 8, 12, 33, 0, time.UTC),
		},
	}

	fx.ExpectEnsureToken()
	fx.Client.InferenceTokenClient.EXPECT().
		AllWithOpts(
			gomock.Any(),
			hcloud.InferenceTokenListOpts{
				ListOpts: hcloud.ListOpts{PerPage: 50},
				Sort:     []string{"id:asc"},
			},
		).
		Return(tokens, nil)

	fx.Client.PricingClient.EXPECT().
		Get(gomock.Any()).
		Return(hcloud.Pricing{
			Currency: "EUR",
		}, nil, nil)

	out, errOut, err := fx.Run(cmd, []string{})

	expOut := fmt.Sprintf(`ID   NAME           KEY PREFIX     TOKEN TYPE    USAGE GROSS   COST CAP     AGE
42   prod-chatbot   hit_a1b2c3d4   usage-based   € 6.5481      € 100.0000   %s
`, util.Age(tokens[0].Created, time.Now()))

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}

func TestListByTokenType(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	time.Local = time.UTC

	cmd := token.ListCmd.CobraCommand(fx.State())

	tokens := []*hcloud.InferenceToken{
		{
			ID:   99,
			Name: "prod-chatbot-sub",
			Labels: map[string]string{
				"env": "production",
			},
			InferenceTokenType: &hcloud.InferenceTokenType{
				ID:          42,
				Name:        "subscription",
				Kind:        hcloud.InferenceTokenKindSubscription,
				Description: "Subscription Model L",
				Available:   true,
				Prices: &hcloud.InferenceTokenTypePrices{
					Hourly: hcloud.Price{
						Gross: "1.1900",
						Net:   "1.0000",
					},
					Monthly: hcloud.Price{
						Gross: "23.8000",
						Net:   "20.0000",
					},
				},
				DeprecatableResource: hcloud.DeprecatableResource{},
			},
			KeyPrefix: "hit_a1b2c3d4",
			CostCap: &hcloud.Price{
				Net:   "100.0000",
				Gross: "119.0000",
			},
			Usage: hcloud.Price{
				Net:   "5.5026",
				Gross: "6.5481",
			},
			Created: time.Date(2026, 9, 14, 8, 12, 33, 0, time.UTC),
		},
	}

	fx.ExpectEnsureToken()
	fx.Client.InferenceTokenClient.EXPECT().
		AllWithOpts(
			gomock.Any(),
			hcloud.InferenceTokenListOpts{
				ListOpts: hcloud.ListOpts{PerPage: 50},
				Sort:     []string{"id:asc"},
				InferenceTokenType: &hcloud.InferenceTokenType{
					ID:   1,
					Name: "subscription",
				},
			},
		).
		Return(tokens, nil)

	fx.Client.InferenceTokenTypeClient.EXPECT().
		Get(gomock.Any(), "subscription").
		Return(&hcloud.InferenceTokenType{
			ID:   1,
			Name: "subscription",
		}, nil, nil)

	fx.Client.PricingClient.EXPECT().
		Get(gomock.Any()).
		Return(hcloud.Pricing{
			Currency: "EUR",
		}, nil, nil)

	out, errOut, err := fx.Run(cmd, []string{"--type", "subscription"})

	expOut := fmt.Sprintf(`ID   NAME               KEY PREFIX     TOKEN TYPE     USAGE GROSS   COST CAP     AGE
99   prod-chatbot-sub   hit_a1b2c3d4   subscription   -             € 100.0000   %s
`, util.Age(tokens[0].Created, time.Now()))

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
