package endpoint

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/laiambryant/mtg-sdk-go/client"
	"github.com/laiambryant/mtg-sdk-go/query"
)

type fakeHTTP struct {
	fn func(req *http.Request) (*http.Response, error)
}

func (f *fakeHTTP) Do(req *http.Request) (*http.Response, error) { return f.fn(req) }

func newTestClient(fn func(req *http.Request) (*http.Response, error)) *client.Client {
	return client.NewHTTPClient(&fakeHTTP{fn: fn}, client.WithBaseURL("http://example"))
}

func TestNew(t *testing.T) {
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		return client.NewMockResponse(200, `{"cards":[]}`), nil
	})
	e := New[struct{}](c, "cards", "cards", "card")
	if e.Client != c || e.Path != "cards" || e.ListKey != "cards" || e.SingleKey != "card" {
		t.Fatalf("endpoint fields not set correctly: %+v", e)
	}
}

func TestGet_Success(t *testing.T) {
	type Item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != "http://example/cards/123" {
			t.Fatalf("unexpected url: %s", req.URL.String())
		}
		return client.NewMockResponse(200, `{"card":{"id":"123","name":"bob"}}`), nil
	})
	e := New[Item](c, "cards", "cards", "card")
	it, err := e.Get(context.Background(), "123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if it.ID != "123" || it.Name != "bob" {
		t.Fatalf("unexpected item: %+v", it)
	}
}

func TestGet_FetchError(t *testing.T) {
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("boom")
	})
	e := New[struct{}](c, "cards", "cards", "card")
	_, err := e.Get(context.Background(), "1")
	var re *client.RequestError
	if !errors.As(err, &re) {
		t.Fatalf("expected RequestError, got %T: %v", err, err)
	}
}

func TestGet_OuterDecodeError(t *testing.T) {
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		return client.NewMockResponse(200, `not-json`), nil
	})
	e := New[struct{}](c, "cards", "cards", "card")
	_, err := e.Get(context.Background(), "1")
	var de *DecodeError
	if !errors.As(err, &de) {
		t.Fatalf("expected DecodeError, got %T: %v", err, err)
	}
	if !strings.Contains(de.Error(), "/cards/1") {
		t.Fatalf("error should mention resource: %v", de)
	}
	if de.Unwrap() == nil {
		t.Fatalf("expected wrapped error")
	}
}

func TestGet_MissingKeyError(t *testing.T) {
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		return client.NewMockResponse(200, `{"wrong_key":{}}`), nil
	})
	e := New[struct{}](c, "cards", "cards", "card")
	_, err := e.Get(context.Background(), "1")
	var de *DecodeError
	if !errors.As(err, &de) {
		t.Fatalf("expected DecodeError for missing key, got %T: %v", err, err)
	}
}

func TestGet_InnerDecodeError(t *testing.T) {
	type Item struct {
		ID int `json:"id"`
	}
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		return client.NewMockResponse(200, `{"card":"not_an_object"}`), nil
	})
	e := New[Item](c, "cards", "cards", "card")
	_, err := e.Get(context.Background(), "1")
	var de *DecodeError
	if !errors.As(err, &de) {
		t.Fatalf("expected DecodeError for inner decode, got %T: %v", err, err)
	}
}

func TestList_NilQuery(t *testing.T) {
	type Item struct {
		ID string `json:"id"`
	}
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != "http://example/cards" {
			t.Fatalf("unexpected url: %s", req.URL.String())
		}
		return client.NewMockResponse(200, `{"cards":[{"id":"1"},{"id":"2"}]}`), nil
	})
	e := New[Item](c, "cards", "cards", "card")
	items, err := e.List(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
}

func TestList_WithQuery(t *testing.T) {
	type Item struct {
		ID string `json:"id"`
	}
	q := query.New().Name("Archangel")
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		if !strings.Contains(req.URL.String(), "name=Archangel") {
			t.Fatalf("query param missing: %s", req.URL.String())
		}
		return client.NewMockResponse(200, `{"cards":[{"id":"9"}]}`), nil
	})
	e := New[Item](c, "cards", "cards", "card")
	items, err := e.List(context.Background(), q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 || items[0].ID != "9" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

func TestList_FetchError(t *testing.T) {
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("boom")
	})
	e := New[struct{}](c, "cards", "cards", "card")
	_, err := e.List(context.Background(), nil)
	var re *client.RequestError
	if !errors.As(err, &re) {
		t.Fatalf("expected RequestError, got %T: %v", err, err)
	}
}

func TestList_OuterDecodeError(t *testing.T) {
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		return client.NewMockResponse(200, `not-json`), nil
	})
	e := New[struct{}](c, "cards", "cards", "card")
	_, err := e.List(context.Background(), nil)
	var de *DecodeError
	if !errors.As(err, &de) {
		t.Fatalf("expected DecodeError, got %T: %v", err, err)
	}
}

func TestList_MissingKeyError(t *testing.T) {
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		return client.NewMockResponse(200, `{"wrong_key":[]}`), nil
	})
	e := New[struct{}](c, "cards", "cards", "card")
	_, err := e.List(context.Background(), nil)
	var de *DecodeError
	if !errors.As(err, &de) {
		t.Fatalf("expected DecodeError for missing key, got %T: %v", err, err)
	}
}

func TestList_InnerDecodeError(t *testing.T) {
	type Item struct {
		ID int `json:"id"`
	}
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		return client.NewMockResponse(200, `{"cards":"not_an_array"}`), nil
	})
	e := New[Item](c, "cards", "cards", "card")
	_, err := e.List(context.Background(), nil)
	var de *DecodeError
	if !errors.As(err, &de) {
		t.Fatalf("expected DecodeError for inner decode, got %T: %v", err, err)
	}
}
