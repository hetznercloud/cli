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

func TestDescribeModel(t *testing.T) {
	time.Local = time.UTC

	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := token.DescribeModelCmd.CobraCommand(fx.State())
	fx.ExpectEnsureToken()

	token := &hcloud.InferenceToken{
		ID:   42,
		Name: "test1234",
	}
	models := []*hcloud.InferenceTokenModel{
		{
			ID:            2,
			Name:          "zai-org/GLM-5.3-Flash",
			Description:   "GLM 5.3 Flash",
			Category:      "public",
			ContextSize:   new(int64(64000)),
			Quantization:  new("NVFP4"),
			ParameterSize: new("320B"),
			Tasks:         []string{"chat", "code", "tool_calling"},
			RequestLimit:  500,
			DeprecatableResource: hcloud.DeprecatableResource{
				Deprecation: &hcloud.DeprecationInfo{
					Announced:        time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
					UnavailableAfter: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
				},
			},
			Usages: hcloud.InferenceTokenModelUsages{
				Unbatched: hcloud.InferenceTokenModelUsageUnbatched{
					Cached: &hcloud.InferenceTokenModelUsage{
						Amount: "12345600",
						Usage: hcloud.Price{
							Net:   "1.0000",
							Gross: "1.1900",
						},
					},
					Input: &hcloud.InferenceTokenModelUsage{
						Amount: "9999",
						Usage: hcloud.Price{
							Net:   "0.1000",
							Gross: "0.1190",
						},
					},
					Output: &hcloud.InferenceTokenModelUsage{
						Amount: "42000000",
						Usage: hcloud.Price{
							Net:   "123.0099",
							Gross: "146,3818",
						},
					},
				},
				Batched: hcloud.InferenceTokenModelUsageBatched{
					Cached: &hcloud.InferenceTokenModelUsage{
						Amount: "12345600",
						Usage: hcloud.Price{
							Net:   "1.0000",
							Gross: "1.1900",
						},
					},
					Input: &hcloud.InferenceTokenModelUsage{
						Amount: "9999",
						Usage: hcloud.Price{
							Net:   "0.1000",
							Gross: "0.1190",
						},
					},
					Hours: &hcloud.InferenceTokenModelUsage{
						Amount: "4",
						Usage: hcloud.Price{
							Net:   "28.9900",
							Gross: "34,4981",
						},
					},
				},
			},
		},
	}

	fx.Client.InferenceTokenClient.EXPECT().
		Get(gomock.Any(), "test1234").
		Return(token, nil, nil)
	fx.Client.InferenceTokenClient.EXPECT().
		AllModels(gomock.Any(), token).
		Return(models, nil)
	fx.Client.PricingClient.EXPECT().
		Get(gomock.Any()).
		Return(hcloud.Pricing{
			Currency: "EUR",
		}, nil, nil)

	out, errOut, err := fx.Run(cmd, []string{"test1234", "zai-org/GLM-5.3-Flash"})

	expOut := fmt.Sprintf(`ID:              2
Name:            zai-org/GLM-5.3-Flash
Description:     GLM 5.3 Flash
Category:        public
Context Size:    64000
Request Limit:   500/min
Quantization:    NVFP4
Parameter Size:  320B

Tasks:
  - chat
  - code
  - tool_calling

Usages:
  Unbatched:
    Cached:
      Tokens:             12345600
      Consumption Gross:  € 1.1900
      Consumption Net:    € 1.0000
    Input:
      Tokens:             9999
      Consumption Gross:  € 0.1190
      Consumption Net:    € 0.1000
    Output:
      Tokens:             42000000
      Consumption Gross:  € 146,3818
      Consumption Net:    € 123.0099
  Batched:
    Cached:
      Tokens:             12345600
      Consumption Gross:  € 1.1900
      Consumption Net:    € 1.0000
    Input:
      Tokens:             9999
      Consumption Gross:  € 0.1190
      Consumption Net:    € 0.1000
    Hours:
      Usage:              4 hours
      Consumption Gross:  € 34,4981
      Consumption Net:    € 28.9900

Deprecation:
  Announced:          %s (%s)
  Unavailable After:  %s (%s)
`, util.Datetime(models[0].Deprecation.Announced), humanize.Time(models[0].Deprecation.Announced),
		util.Datetime(models[0].Deprecation.UnavailableAfter), humanize.Time(models[0].Deprecation.UnavailableAfter))

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
