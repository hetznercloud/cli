package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/hetznercloud/cli/internal/cmd/inference/model"
	"github.com/hetznercloud/cli/internal/testutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestDescribe(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := model.DescribeCmd.CobraCommand(fx.State())
	fx.ExpectEnsureToken()

	fx.Client.InferenceModelClient.EXPECT().
		Get(gomock.Any(), "test").
		Return(&hcloud.InferenceModel{
			ID:            7,
			Name:          "Qwen/Qwen3.8-27B",
			Category:      "public",
			Quantization:  new("BF16"),
			Description:   "Qwen 3.8 27B",
			ParameterSize: new("27B"),
			ContextSize:   new(int64(32768)),
			Tasks:         []string{"chat", "code", "tool_calling"},
			Prices: hcloud.InferenceModelPrices{
				Unbatched: hcloud.InferenceModelUnbatchedPrices{
					Input: &hcloud.Price{
						Net:   "0.2500",
						Gross: "0.2975",
					},
					Cached: &hcloud.Price{
						Net:   "0.0500",
						Gross: "0.0595",
					},
					Output: &hcloud.Price{
						Net:   "0.6000",
						Gross: "0.7140",
					},
				},
			},
		}, nil, nil)

	fx.Client.PricingClient.EXPECT().
		Get(gomock.Any()).
		Return(hcloud.Pricing{
			Currency: "EUR",
		}, nil, nil)

	out, errOut, err := fx.Run(cmd, []string{"test"})

	expOut := `ID:              7
Name:            Qwen/Qwen3.8-27B
Description:     Qwen 3.8 27B
Category:        public
Context Size:    32768
Parameter Size:  27B
Quantization:    BF16

Tasks:
  - chat
  - code
  - tool_calling

Prices:
  Unbatched:
    Cached (1M):  € 0.0595
    Input (1M):   € 0.2975
    Output (1M):  € 0.7140
`

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}

func TestDescribeHourly(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := model.DescribeCmd.CobraCommand(fx.State())
	fx.ExpectEnsureToken()

	fx.Client.InferenceModelClient.EXPECT().
		Get(gomock.Any(), "test").
		Return(&hcloud.InferenceModel{
			ID:            7,
			Name:          "openai/whisper-large-v3",
			Description:   "OpenAI Whisper Large v3",
			Category:      "public",
			Quantization:  new("FP16"),
			ParameterSize: new("1.5B"),
			Tasks:         []string{"transcription"},
			Prices: hcloud.InferenceModelPrices{
				Unbatched: hcloud.InferenceModelUnbatchedPrices{
					Hours: &hcloud.Price{
						Net:   "0.3600",
						Gross: "0.4284",
					},
				},
			},
		}, nil, nil)

	fx.Client.PricingClient.EXPECT().
		Get(gomock.Any()).
		Return(hcloud.Pricing{
			Currency: "EUR",
		}, nil, nil)

	out, errOut, err := fx.Run(cmd, []string{"test"})

	expOut := `ID:              7
Name:            openai/whisper-large-v3
Description:     OpenAI Whisper Large v3
Category:        public
Context Size:    -
Parameter Size:  1.5B
Quantization:    FP16

Tasks:
  - transcription

Prices:
  Unbatched:
    Hours (1h):  € 0.4284
`

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
