package api

import (
	"context"
	"net/http"
	"net/url"
)

// A2PickModel is a model as GET /api/providers/:id/models lists it, for
// the tool and vision pickers. Vision stays tri-state: the vision picker
// drops a model only when it is known not to see.
type A2PickModel struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Capabilities struct {
		Vision      *bool `json:"vision"`
		ImageOutput *bool `json:"imageOutput"`
	} `json:"capabilities"`
}

// A2ProviderModels is apiClient.getProviderModels: every model the
// provider offers, enabled or not.
func (c *Client) A2ProviderModels(ctx context.Context, id string) ([]A2PickModel, error) {
	var out struct {
		Models []A2PickModel `json:"models"`
	}
	return out.Models, c.do(ctx, http.MethodGet, "/api/providers/"+url.PathEscape(id)+"/models", nil, &out)
}
