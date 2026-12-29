package server_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hetznercloud/cli/internal/cmd/server"
	"github.com/hetznercloud/cli/internal/testutil"
)

func TestListSortValues(t *testing.T) {
	fx := testutil.NewFixture(t)
	defer fx.Finish()

	cmd := server.ListCmd.CobraCommand(fx.State())

	assert.Contains(t, cmd.Flags().Lookup("sort").Usage, "id, name, created, each optionally followed by :asc or :desc")

	complete, ok := cmd.GetFlagCompletionFunc("sort")
	require.True(t, ok)
	values, _ := complete(cmd, nil, "name")
	assert.Equal(t, []string{"name", "name:asc", "name:desc"}, values)
}
