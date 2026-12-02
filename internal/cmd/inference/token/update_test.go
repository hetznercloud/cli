package token_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/hetznercloud/cli/internal/cmd/inference/token"
	"github.com/hetznercloud/cli/internal/testutil"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func TestUpdateName(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := token.UpdateCmd.CobraCommand(fx.State())
	fx.ExpectEnsureToken()

	fx.Client.InferenceTokenClient.EXPECT().
		Get(gomock.Any(), "123").
		Return(&hcloud.InferenceToken{ID: 123}, nil, nil)
	fx.Client.InferenceTokenClient.EXPECT().
		Update(gomock.Any(), &hcloud.InferenceToken{ID: 123}, hcloud.InferenceTokenUpdateOpts{
			Name: "new-name",
			CostCap: &hcloud.InferenceTokenOptsCostCap{
				Net: "20.00",
			},
		})

	out, errOut, err := fx.Run(cmd, []string{"123", "--name", "new-name", "--cost-cap", "20.00"})

	expOut := "Inference Token 123 updated\n"

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
