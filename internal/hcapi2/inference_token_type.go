package hcapi2

import (
	"context"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// InferenceTokenTypeClient embeds the Hetzner Cloud Inference Token Type client and provides some
// additional helper functions.
type InferenceTokenTypeClient interface {
	hcloud.IInferenceTokenTypeClient
	Names() []string
}

func NewInferenceTokenTypeClient(client *hcloud.InferenceTokenTypeClient) InferenceTokenTypeClient {
	return &inferenceTokenTypeClient{
		IInferenceTokenTypeClient: client,
	}
}

type inferenceTokenTypeClient struct {
	hcloud.IInferenceTokenTypeClient
}

// Names obtains a list of available Inference Token Types. It returns nil if
// Inference Token Type names could not be fetched.
func (c *inferenceTokenTypeClient) Names() []string {
	tokenTypes, err := c.All(context.Background())
	if err != nil || len(tokenTypes) == 0 {
		return nil
	}
	names := make([]string, len(tokenTypes))
	for i, tokenType := range tokenTypes {
		name := tokenType.Name
		if name == "" {
			name = strconv.FormatInt(tokenType.ID, 10)
		}
		names[i] = name
	}
	return names
}
