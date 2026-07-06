// Package query provides a fluent builder for MTG API filter parameters.
//
// Create a query with [New], chain filter methods, and pass the result to the
// endpoint List methods:
//
//	q := query.New().Name("Lotus").Colors("Black").Rarity("Rare").Page(1)
//	cards, err := sdk.Cards.List(ctx, q)
//
// Each method adds one query-string parameter as documented at
// https://docs.magicthegathering.io/; values are URL-encoded when the query
// is serialized.
package query
