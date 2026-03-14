package mtg

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/laiambryant/mtg-sdk-go/client"
)

type fakeHTTPClient struct {
	fn func(req *http.Request) (*http.Response, error)
}

func (f *fakeHTTPClient) Do(req *http.Request) (*http.Response, error) { return f.fn(req) }

func TestNewDefaultsAndEndpoints(t *testing.T) {
	sdk := New()
	if sdk.Client == nil {
		t.Fatalf("expected Client to be non-nil")
	}
	if sdk.Client.BaseURL != "https://api.magicthegathering.io/v1" {
		t.Fatalf("unexpected default BaseURL: %s", sdk.Client.BaseURL)
	}
	if sdk.Cards == nil || sdk.Cards.Path != "cards" {
		t.Fatalf("Cards endpoint not initialized correctly: %+v", sdk.Cards)
	}
	if sdk.Sets == nil || sdk.Sets.Path != "sets" {
		t.Fatalf("Sets endpoint not initialized correctly: %+v", sdk.Sets)
	}
	if sdk.Cards.Client != sdk.Client || sdk.Sets.Client != sdk.Client {
		t.Fatalf("endpoints should share the same client instance")
	}
}

func TestNewWithOptions(t *testing.T) {
	fake := &fakeHTTPClient{fn: func(req *http.Request) (*http.Response, error) {
		return client.NewMockResponse(200, `{}`), nil
	}}
	sdk := New(client.WithBaseURL("http://example"), client.WithUserAgent("custom"), client.WithHTTPClient(fake))
	if sdk.Client.BaseURL != "http://example" {
		t.Fatalf("expected base url override, got %s", sdk.Client.BaseURL)
	}
	if sdk.Client.UserAgent != "custom" {
		t.Fatalf("expected user agent override, got %s", sdk.Client.UserAgent)
	}
}

func TestGetTypes_Success(t *testing.T) {
	sdk := New(client.WithBaseURL("http://example"), client.WithHTTPClient(&fakeHTTPClient{
		fn: func(req *http.Request) (*http.Response, error) {
			return client.NewMockResponse(200, `{"types":["Creature","Instant","Sorcery"]}`), nil
		},
	}))
	types, err := sdk.GetTypes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(types) != 3 || types[0] != "Creature" {
		t.Fatalf("unexpected types: %v", types)
	}
}

func TestGetTypes_FetchError(t *testing.T) {
	sdk := New(client.WithBaseURL("http://example"), client.WithHTTPClient(&fakeHTTPClient{
		fn: func(req *http.Request) (*http.Response, error) {
			return nil, errors.New("net error")
		},
	}))
	_, err := sdk.GetTypes(context.Background())
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestGetTypes_DecodeError(t *testing.T) {
	sdk := New(client.WithBaseURL("http://example"), client.WithHTTPClient(&fakeHTTPClient{
		fn: func(req *http.Request) (*http.Response, error) {
			return client.NewMockResponse(200, `not-json`), nil
		},
	}))
	_, err := sdk.GetTypes(context.Background())
	if err == nil {
		t.Fatalf("expected decode error")
	}
}

func TestGetSubtypes_Success(t *testing.T) {
	sdk := New(client.WithBaseURL("http://example"), client.WithHTTPClient(&fakeHTTPClient{
		fn: func(req *http.Request) (*http.Response, error) {
			return client.NewMockResponse(200, `{"subtypes":["Human","Angel"]}`), nil
		},
	}))
	subtypes, err := sdk.GetSubtypes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(subtypes) != 2 {
		t.Fatalf("unexpected subtypes: %v", subtypes)
	}
}

func TestGetSupertypes_Success(t *testing.T) {
	sdk := New(client.WithBaseURL("http://example"), client.WithHTTPClient(&fakeHTTPClient{
		fn: func(req *http.Request) (*http.Response, error) {
			return client.NewMockResponse(200, `{"supertypes":["Basic","Legendary"]}`), nil
		},
	}))
	supertypes, err := sdk.GetSupertypes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(supertypes) != 2 {
		t.Fatalf("unexpected supertypes: %v", supertypes)
	}
}

func TestGetFormats_Success(t *testing.T) {
	sdk := New(client.WithBaseURL("http://example"), client.WithHTTPClient(&fakeHTTPClient{
		fn: func(req *http.Request) (*http.Response, error) {
			return client.NewMockResponse(200, `{"formats":["Standard","Modern","Legacy"]}`), nil
		},
	}))
	formats, err := sdk.GetFormats(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(formats) != 3 {
		t.Fatalf("unexpected formats: %v", formats)
	}
}

func TestGenerateBooster_Success(t *testing.T) {
	body := `{"cards":[{"id":"ktk-1","name":"Zurgo","type":"Creature","rarity":"Mythic Rare","set":"KTK","setName":"Khans of Tarkir","artist":"Karl","layout":"normal"}]}`
	sdk := New(client.WithBaseURL("http://example"), client.WithHTTPClient(&fakeHTTPClient{
		fn: func(req *http.Request) (*http.Response, error) {
			return client.NewMockResponse(200, body), nil
		},
	}))
	cards, err := sdk.GenerateBooster(context.Background(), "KTK")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cards) != 1 || cards[0].ID != "ktk-1" {
		t.Fatalf("unexpected cards: %+v", cards)
	}
}

func TestGenerateBooster_FetchError(t *testing.T) {
	sdk := New(client.WithBaseURL("http://example"), client.WithHTTPClient(&fakeHTTPClient{
		fn: func(req *http.Request) (*http.Response, error) {
			return nil, errors.New("net error")
		},
	}))
	_, err := sdk.GenerateBooster(context.Background(), "KTK")
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestGenerateBooster_DecodeError(t *testing.T) {
	sdk := New(client.WithBaseURL("http://example"), client.WithHTTPClient(&fakeHTTPClient{
		fn: func(req *http.Request) (*http.Response, error) {
			return client.NewMockResponse(200, `{"cards":"not_an_array"}`), nil
		},
	}))
	_, err := sdk.GenerateBooster(context.Background(), "KTK")
	if err == nil {
		t.Fatalf("expected decode error")
	}
}
