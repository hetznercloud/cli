package token_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/hetznercloud/cli/internal/cmd/inference/token"
	"github.com/hetznercloud/cli/internal/testutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestListModels(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	time.Local = time.UTC

	cmd := token.ListModelsCmd.CobraCommand(fx.State())

	fx.ExpectEnsureToken()
	fx.Client.InferenceTokenClient.EXPECT().
		Get(gomock.Any(), "my-token").
		Return(&hcloud.InferenceToken{ID: 123}, nil, nil)
	fx.Client.InferenceTokenClient.EXPECT().
		AllModelsWithOpts(
			gomock.Any(),
			&hcloud.InferenceToken{ID: 123},
			hcloud.InferenceTokenModelListOpts{
				ListOpts: hcloud.ListOpts{PerPage: 50},
			},
		).
		Return([]*hcloud.InferenceTokenModel{
			{
				ID:             7,
				Name:           "Qwen/Qwen3.8-27B",
				Category:       "public",
				Quantization:   new("BF16"),
				ParameterSize:  new("27B"),
				ContextSize:    new(int64(32768)),
				Tasks:          []string{"chat", "code", "tool_calling"},
				Icon:           nil,
				InferenceToken: &hcloud.InferenceToken{ID: 658676205486081},
				RequestLimit:   100,
				Usages: hcloud.InferenceTokenModelUsages{
					Unbatched: hcloud.InferenceTokenModelUsageUnbatched{
						Input: &hcloud.InferenceTokenModelUsage{
							Amount: "12400000.000",
							Usage: hcloud.Price{
								Net:   "3.1000",
								Gross: "3.6890",
							},
						},
						Cached: &hcloud.InferenceTokenModelUsage{
							Amount: "800000.000",
							Usage: hcloud.Price{
								Net:   "0.0400",
								Gross: "0.0476",
							},
						},
						Output: &hcloud.InferenceTokenModelUsage{
							Amount: "3100000.000",
							Usage: hcloud.Price{
								Net:   "1.8600",
								Gross: "2.2134",
							},
						},
					},
				},
			},
			{
				ID:             9,
				Name:           "OpenAI/whisper-large-v3",
				Category:       "public",
				Quantization:   new("FP16"),
				ParameterSize:  new("27B"),
				ContextSize:    new(int64(32768)),
				Tasks:          []string{"transcription"},
				Icon:           nil,
				InferenceToken: &hcloud.InferenceToken{ID: 658676205486081},
				RequestLimit:   150,
				Usages: hcloud.InferenceTokenModelUsages{
					Unbatched: hcloud.InferenceTokenModelUsageUnbatched{
						Input:  nil,
						Cached: nil,
						Output: nil,
						Hours: &hcloud.InferenceTokenModelUsage{
							Amount: "31.4500",
							Usage: hcloud.Price{
								Net:   "12.8600",
								Gross: "15.2134",
							},
						},
					},
					Batched: hcloud.InferenceTokenModelUsageBatched{
						Input:  nil,
						Cached: nil,
						Output: nil,
						Hours: &hcloud.InferenceTokenModelUsage{
							Amount: "105.5591",
							Usage: hcloud.Price{
								Net:   "120.8600",
								Gross: "150.2134",
							},
						},
					},
				},
			},
		}, nil)
	fx.Client.PricingClient.EXPECT().
		Get(gomock.Any()).
		Return(hcloud.Pricing{
			Currency: "EUR",
		}, nil, nil)

	out, errOut, err := fx.Run(cmd, []string{"my-token"})

	expOut := `ID   NAME                      UNITS       USAGE TYPE   AMOUNT         CONSUMPTION NET   CONSUMPTION GROSS   REQUEST LIMIT
7    Qwen/Qwen3.8-27B          Unbatched   Cached       800000.000     € 0.0400          € 0.0476            100/min
                                           Input        12400000.000   € 3.1000          € 3.6890
                                           Output       3100000.000    € 1.8600          € 2.2134
9    OpenAI/whisper-large-v3   Unbatched   Hours        31.4500        € 12.8600         € 15.2134           150/min
                               Batched     Hours        105.5591       € 120.8600        € 150.2134
`

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
