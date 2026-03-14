package mtg

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/laiambryant/mtg-sdk-go/client"
	"github.com/laiambryant/mtg-sdk-go/endpoint"
	"github.com/laiambryant/mtg-sdk-go/models"
)

type MTG struct {
	Client *client.Client
	Cards  *endpoint.Endpoint[models.Card]
	Sets   *endpoint.Endpoint[models.Set]
}

func New(opts ...client.Option) *MTG {
	c := client.NewHTTPClient(nil, opts...)
	return &MTG{
		Client: c,
		Cards:  endpoint.New[models.Card](c, "cards", "cards", "card"),
		Sets:   endpoint.New[models.Set](c, "sets", "sets", "set"),
	}
}

func (m *MTG) GetTypes(ctx context.Context) ([]string, error) {
	return m.fetchStringSlice(ctx, "/types", "types")
}

func (m *MTG) GetSubtypes(ctx context.Context) ([]string, error) {
	return m.fetchStringSlice(ctx, "/subtypes", "subtypes")
}

func (m *MTG) GetSupertypes(ctx context.Context) ([]string, error) {
	return m.fetchStringSlice(ctx, "/supertypes", "supertypes")
}

func (m *MTG) GetFormats(ctx context.Context) ([]string, error) {
	return m.fetchStringSlice(ctx, "/formats", "formats")
}

func (m *MTG) GenerateBooster(ctx context.Context, setCode string) ([]models.Card, error) {
	data, err := m.Client.Get(ctx, "/sets/"+setCode+"/booster")
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Cards []models.Card `json:"cards"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, fmt.Errorf("decode booster response for %s: %w", setCode, err)
	}
	return wrapper.Cards, nil
}

func (m *MTG) fetchStringSlice(ctx context.Context, path, key string) ([]string, error) {
	data, err := m.Client.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	var wrapper map[string][]string
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, fmt.Errorf("decode response for %s: %w", path, err)
	}
	return wrapper[key], nil
}
