package hcapi2

import (
	"context"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// InferenceTokenClient embeds the Hetzner Cloud Inference Token client and provides some
// additional helper functions.
type InferenceTokenClient interface {
	hcloud.IInferenceTokenClient
	Names() []string
	LabelKeys(string) []string
}

func NewInferenceTokenClient(client *hcloud.InferenceTokenClient) InferenceTokenClient {
	return &inferenceTokenClient{
		IInferenceTokenClient: client,
	}
}

type inferenceTokenClient struct {
	hcloud.IInferenceTokenClient
}

// Names obtains a list of available Inference Tokens. It returns nil if
// Inference Token names could not be fetched.
func (c *inferenceTokenClient) Names() []string {
	tokens, err := c.All(context.Background())
	if err != nil || len(tokens) == 0 {
		return nil
	}
	names := make([]string, len(tokens))
	for i, token := range tokens {
		name := token.Name
		if name == "" {
			name = strconv.FormatInt(token.ID, 10)
		}
		names[i] = name
	}
	return names
}

// LabelKeys returns a slice containing the keys of all labels assigned to
// the Inference Token with the passed name or id.
func (c *inferenceTokenClient) LabelKeys(nameOrID string) []string {
	token, _, err := c.Get(context.Background(), nameOrID)
	if err != nil || token == nil || len(token.Labels) == 0 {
		return nil
	}
	return labelKeys(token.Labels)
}
