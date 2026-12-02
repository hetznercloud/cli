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

func TestLabelAdd(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := token.LabelCmds.AddCobraCommand(fx.State())
	fx.ExpectEnsureToken()

	fx.Client.InferenceTokenClient.EXPECT().
		Get(gomock.Any(), "123").
		Return(&hcloud.InferenceToken{ID: 123}, nil, nil)
	fx.Client.InferenceTokenClient.EXPECT().
		Update(gomock.Any(), &hcloud.InferenceToken{ID: 123}, hcloud.InferenceTokenUpdateOpts{
			Labels: map[string]string{
				"key": "value",
			},
		})

	out, errOut, err := fx.Run(cmd, []string{"123", "key=value"})

	expOut := "Label(s) key added to Inference Token 123\n"

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}

func TestLabelRemove(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := token.LabelCmds.RemoveCobraCommand(fx.State())
	fx.ExpectEnsureToken()

	tok := &hcloud.InferenceToken{
		ID: 123,
		Labels: map[string]string{
			"key": "value",
		},
	}

	fx.Client.InferenceTokenClient.EXPECT().
		Get(gomock.Any(), "123").
		Return(tok, nil, nil)
	fx.Client.InferenceTokenClient.EXPECT().
		Update(gomock.Any(), tok, hcloud.InferenceTokenUpdateOpts{
			Labels: make(map[string]string),
		})

	out, errOut, err := fx.Run(cmd, []string{"123", "key"})

	expOut := "Label(s) key removed from Inference Token 123\n"

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}
