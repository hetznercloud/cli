package token_test

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/hetznercloud/cli/internal/cmd/inference/token"
	"github.com/hetznercloud/cli/internal/testutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestCreate(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := token.CreateCmd.CobraCommand(fx.State())
	fx.ExpectEnsureToken()

	fx.Client.InferenceTokenTypeClient.EXPECT().
		Get(gomock.Any(), "usgb").
		Return(&hcloud.InferenceTokenType{Name: "usgb"}, nil, nil)

	fx.Client.InferenceTokenClient.EXPECT().
		Create(gomock.Any(), hcloud.InferenceTokenCreateOpts{
			Name:               "test",
			InferenceTokenType: &hcloud.InferenceTokenType{Name: "usgb"},
			CostCap:            &hcloud.InferenceTokenOptsCostCap{Net: "10.00"},
		}).
		Return(&hcloud.InferenceTokenCreateResult{
			InferenceToken: &hcloud.InferenceToken{
				ID:   123,
				Name: "test",
			},
			Key: "my-super-secret-key",
		}, nil, nil)

	out, errOut, err := fx.Run(cmd, []string{"--name", "test", "--type", "usgb", "--cost-cap", "10.00"})

	expOut := `Inference Token 123 created
Key: my-super-secret-key
Please note down this key, it will not be shown again.
`

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
