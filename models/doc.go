// Package models contains the data types returned by the Magic: The
// Gathering API.
//
// Each type corresponds directly to the JSON structure documented at
// https://docs.magicthegathering.io/. Optional fields that may be absent in
// the API response are represented as pointer types so that callers can
// distinguish between a zero value and an absent value.
//
// Top-level response types:
//
//   - [Card] — a single card from /cards, including [Ruling], [ForeignName],
//     and [Legality] details
//   - [Set] — a card set from /sets
package models
