package hcapi2

import (
	"context"
	"strconv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

// InferenceModelClient embeds the Hetzner Cloud Inference Model client and provides some
// additional helper functions.
type InferenceModelClient interface {
	hcloud.IInferenceModelClient
	Names() []string
}

func NewInferenceModelClient(client *hcloud.InferenceModelClient) InferenceModelClient {
	return &inferenceModelClient{
		IInferenceModelClient: client,
	}
}

type inferenceModelClient struct {
	hcloud.IInferenceModelClient
}

// Names obtains a list of available Inference Models. It returns nil if
// Inference Model names could not be fetched.
func (c *inferenceModelClient) Names() []string {
	models, err := c.All(context.Background())
	if err != nil || len(models) == 0 {
		return nil
	}
	names := make([]string, len(models))
	for i, model := range models {
		name := model.Name
		if name == "" {
			name = strconv.FormatInt(model.ID, 10)
		}
		names[i] = name
	}
	return names
}
