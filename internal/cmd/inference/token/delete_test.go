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

func TestDelete(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := token.DeleteCmd.CobraCommand(fx.State())
	fx.ExpectEnsureToken()

	token := &hcloud.InferenceToken{
		ID:   123,
		Name: "test",
	}

	fx.Client.InferenceTokenClient.EXPECT().
		Get(gomock.Any(), "test").
		Return(token, nil, nil)
	fx.Client.InferenceTokenClient.EXPECT().
		Delete(gomock.Any(), token).
		Return(nil, nil)

	out, errOut, err := fx.Run(cmd, []string{"test"})

	expOut := "Inference Token test deleted\n"

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, expOut, out)
}

func TestDeleteMultiple(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := token.DeleteCmd.CobraCommand(fx.State())
	fx.ExpectEnsureToken()

	tokens := []*hcloud.InferenceToken{
		{
			ID:   123,
			Name: "test1",
		},
		{
			ID:   456,
			Name: "test2",
		},
		{
			ID:   789,
			Name: "test3",
		},
	}

	var names []string
	for _, tok := range tokens {
		names = append(names, tok.Name)
		fx.Client.InferenceTokenClient.EXPECT().
			Get(gomock.Any(), tok.Name).
			Return(tok, nil, nil)
		fx.Client.InferenceTokenClient.EXPECT().
			Delete(gomock.Any(), tok).
			Return(nil, nil)
	}

	out, errOut, err := fx.Run(cmd, names)

	require.NoError(t, err)
	assert.Equal(t, ExperimentalWarning, errOut)
	assert.Equal(t, "Inference Tokens test1, test2, test3 deleted\n", out)
}
