package endpoint

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/laiambryant/mtg-sdk-go/client"
	"github.com/laiambryant/mtg-sdk-go/query"
)

type Endpoint[T any] struct {
	Client    *client.Client
	Path      string
	ListKey   string
	SingleKey string
}

func New[T any](c *client.Client, path, listKey, singleKey string) *Endpoint[T] {
	return &Endpoint[T]{
		Client:    c,
		Path:      path,
		ListKey:   listKey,
		SingleKey: singleKey,
	}
}

func (e *Endpoint[T]) Get(ctx context.Context, id string) (T, error) {
	var item T
	path := fmt.Sprintf("/%s/%s", e.Path, id)
	data, err := e.Client.Get(ctx, path)
	if err != nil {
		return item, err
	}
	var wrapper map[string]json.RawMessage
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return item, &DecodeError{Resource: path, Err: err}
	}
	raw, ok := wrapper[e.SingleKey]
	if !ok {
		return item, &DecodeError{Resource: path, Err: fmt.Errorf("key %q not found in response", e.SingleKey)}
	}
	if err := json.Unmarshal(raw, &item); err != nil {
		return item, &DecodeError{Resource: path, Err: err}
	}
	return item, nil
}

func (e *Endpoint[T]) List(ctx context.Context, q *query.Query) ([]T, error) {
	qs := ""
	if q != nil {
		qs = q.Build()
	}
	path := fmt.Sprintf("/%s%s", e.Path, qs)
	data, err := e.Client.Get(ctx, path)
	if err != nil {
		return nil, err
	}
	var wrapper map[string]json.RawMessage
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, &DecodeError{Resource: "/" + e.Path, Err: err}
	}
	raw, ok := wrapper[e.ListKey]
	if !ok {
		return nil, &DecodeError{Resource: "/" + e.Path, Err: fmt.Errorf("key %q not found in response", e.ListKey)}
	}
	var items []T
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, &DecodeError{Resource: "/" + e.Path, Err: err}
	}
	return items, nil
}
