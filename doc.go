// Package mtg provides a Go SDK for the Magic: The Gathering API.
//
// The SDK wraps the REST API at https://api.magicthegathering.io/v1 and
// exposes typed endpoints for cards and sets, plus helpers for types,
// subtypes, supertypes, formats, and booster generation.
//
// # Quick start
//
//	sdk := mtg.New()
//
//	// Card and set endpoints
//	card, err := sdk.Cards.Get(ctx, "386616")
//	sets, err := sdk.Sets.List(ctx, nil)
//
//	// Metadata helpers
//	types, err := sdk.GetTypes(ctx)
//	formats, err := sdk.GetFormats(ctx)
//
//	// Generate a booster pack for a set
//	booster, err := sdk.GenerateBooster(ctx, "KTK")
//
// # Configuration
//
// Pass functional options to New to override defaults:
//
//	sdk := mtg.New(
//	    client.WithBaseURL("https://api.magicthegathering.io/v1"),
//	    client.WithUserAgent("my-app/1.0"),
//	    client.WithCache(5*time.Minute),
//	)
//
// # Zero external dependencies
//
// The SDK uses only the Go standard library.
package mtg
