package model_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/hetznercloud/cli/internal/cmd/inference/model"
	"github.com/hetznercloud/cli/internal/testutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestList(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	time.Local = time.UTC

	cmd := model.ListCmd.CobraCommand(fx.State())

	fx.ExpectEnsureToken()
	fx.Client.InferenceModelClient.EXPECT().
		AllWithOpts(
			gomock.Any(),
			hcloud.InferenceModelListOpts{
				ListOpts: hcloud.ListOpts{PerPage: 50},
			},
		).
		Return([]*hcloud.InferenceModel{
			{
				ID:            7,
				Name:          "Qwen/Qwen3.8-27B",
				Category:      "public",
				Quantization:  new("BF16"),
				ParameterSize: new("27B"),
				ContextSize:   new(int64(32768)),
				Tasks:         []string{"chat", "code", "tool_calling"},
			},
			{
				ID:            9,
				Name:          "openai/whisper-1",
				Category:      "public",
				Quantization:  new("FP16"),
				ParameterSize: new("1.5B"),
				ContextSize:   new(int64(448)),
				Tasks:         []string{"transcription"},
				DeprecatableResource: hcloud.DeprecatableResource{
					Deprecation: &hcloud.DeprecationInfo{
						UnavailableAfter: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC),
						Announced:        time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
					},
				},
			},
		}, nil)
	out, errOut, err := fx.Run(cmd, []string{})

	expOut := `ID   NAME               TASKS                    CONTEXT SIZE   PARAMETER SIZE   QUANTIZATION   DEPRECATED
7    Qwen/Qwen3.8-27B   chat,code,tool_calling   32768          27B              BF16           -
9    openai/whisper-1   transcription            448            1.5B             FP16           2027-02-01 00:00:00 UTC
`

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
