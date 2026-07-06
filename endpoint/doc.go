// Package endpoint provides the generic HTTP endpoint used internally by the
// MTG SDK.
//
// [Endpoint] is a thin wrapper around [client.Client] that fetches a path and
// unmarshals the JSON response body into a typed value. The MTG API wraps
// every response in a keyed object (e.g. {"cards": [...]}), so each endpoint
// is configured with the list and single-item wrapper keys at construction.
//
// Callers working directly with the SDK should use the endpoints exposed on
// [mtg.MTG] (Cards, Sets) rather than constructing Endpoint values themselves.
package endpoint
