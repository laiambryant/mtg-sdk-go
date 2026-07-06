# MTG Go SDK

A Go SDK for the [Magic: The Gathering API](https://docs.magicthegathering.io).

[![Quality](https://github.com/laiambryant/mtg-sdk-go/actions/workflows/test.yml/badge.svg)](https://github.com/laiambryant/mtg-sdk-go/actions/workflows/test.yml)
[![Coverage Status](https://coveralls.io/repos/github/laiambryant/mtg-sdk-go/badge.svg?branch=main)](https://coveralls.io/github/laiambryant/mtg-sdk-go?branch=main)
[![Go Report Card](https://goreportcard.com/badge/github.com/laiambryant/mtg-sdk-go)](https://goreportcard.com/report/github.com/laiambryant/mtg-sdk-go)
[![Go Reference](https://pkg.go.dev/badge/github.com/laiambryant/mtg-sdk-go.svg)](https://pkg.go.dev/github.com/laiambryant/mtg-sdk-go)
[![GitHub license](https://img.shields.io/github/license/laiambryant/mtg-sdk-go.svg)](https://github.com/laiambryant/mtg-sdk-go/blob/main/LICENSE)

## Installation

```bash
go get github.com/laiambryant/mtg-sdk-go
```

## Quick Start

```go
sdk := mtg.New()

card, err := sdk.Cards.Get(context.Background(), "386616")
cards, err := sdk.Cards.List(context.Background(), nil)

set, err := sdk.Sets.Get(context.Background(), "KTK")
sets, err := sdk.Sets.List(context.Background(), nil)

types, err := sdk.GetTypes(context.Background())
subtypes, err := sdk.GetSubtypes(context.Background())
supertypes, err := sdk.GetSupertypes(context.Background())
formats, err := sdk.GetFormats(context.Background())

booster, err := sdk.GenerateBooster(context.Background(), "KTK")
```

## Configuration

Pass options to [`mtg.New`](mtg.go):

- `WithBaseURL(url)` — Override the API base URL
- `WithUserAgent(ua)` — Set a custom User-Agent header
- `WithHTTPClient(client)` — Provide a custom HTTP client
- `WithCache(ttl)` — Enable in-memory response caching with a TTL

```go
sdk := mtg.New(
    client.WithCache(5 * time.Minute),
    client.WithUserAgent("my-app/1.0"),
)
```

## Filtering with the Query Builder

Use [`query.New()`](query/query.go) to build typed filter parameters and pass the result to `List`.

```go
q := query.New().
    Name("Archangel Avacyn").
    CardType("Creature").
    Colors("W").
    Rarity("Mythic Rare").
    Page(1).
    PageSize(20)

cards, err := sdk.Cards.List(context.Background(), q)
```

Passing `nil` returns the unfiltered list. All query methods are chainable.

### Card filters

| Method | API param | Example |
|---|---|---|
| `Name(s)` | `name` | `.Name("Dragon")` |
| `Layout(s)` | `layout` | `.Layout("normal")` |
| `CMC(f)` | `cmc` | `.CMC(3)` |
| `Colors(s...)` | `colors` | `.Colors("R","G")` |
| `ColorIdentity(s...)` | `colorIdentity` | `.ColorIdentity("W")` |
| `CardType(s)` | `type` | `.CardType("Creature")` |
| `Supertypes(s...)` | `supertypes` | `.Supertypes("Legendary")` |
| `Types(s...)` | `types` | `.Types("Creature")` |
| `Subtypes(s...)` | `subtypes` | `.Subtypes("Dragon")` |
| `Rarity(s)` | `rarity` | `.Rarity("Rare")` |
| `SetCode(s)` | `set` | `.SetCode("KTK")` |
| `SetName(s)` | `setName` | `.SetName("Khans of Tarkir")` |
| `Text(s)` | `text` | `.Text("flying")` |
| `Flavor(s)` | `flavor` | `.Flavor("For Zendikar")` |
| `Artist(s)` | `artist` | `.Artist("John Avon")` |
| `Number(s)` | `number` | `.Number("123")` |
| `Power(s)` | `power` | `.Power("4")` |
| `Toughness(s)` | `toughness` | `.Toughness("4")` |
| `Loyalty(i)` | `loyalty` | `.Loyalty(3)` |
| `Language(s)` | `language` | `.Language("en")` |
| `GameFormat(s)` | `gameFormat` | `.GameFormat("Modern")` |
| `Legality(s)` | `legality` | `.Legality("Legal")` |
| `OrderBy(s)` | `orderBy` | `.OrderBy("name")` |
| `Random(b)` | `random` | `.Random(true)` |
| `Contains(s)` | `contains` | `.Contains("imageUrl")` |
| `ID(s)` | `id` | `.ID("abc123")` |
| `MultiverseID(i)` | `multiverseid` | `.MultiverseID(12345)` |

### Set filters

| Method | API param | Example |
|---|---|---|
| `Name(s)` | `name` | `.Name("Khans")` |
| `Block(s)` | `block` | `.Block("Khans of Tarkir")` |

### Pagination

| Method | API param | Default |
|---|---|---|
| `Page(i)` | `page` | 1 |
| `PageSize(i)` | `pageSize` | 100 |

## API

### SDK

- [`MTG`](mtg.go) — Main SDK type with `Cards`, `Sets` endpoints and helpers

### Client

- [`client.Client`](client/client.go) — HTTP client with optional caching
- [`client.Option`](client/client_options.go) — Functional configuration options
- [`client.ErrNotFound`](client/errors.go) — Sentinel error for 404 responses
- [`client.HTTPError`](client/errors.go) — Non-2xx HTTP response error
- [`client.RequestError`](client/errors.go) — Request creation or transport error

### Endpoints

- [`endpoint.Endpoint[T]`](endpoint/endpoint.go) — Generic endpoint with `Get` and `List`
- [`endpoint.DecodeError`](endpoint/errors.go) — JSON decoding error

### Query

- [`query.Query`](query/query.go) — Typed builder for all API filter and pagination parameters

### Models

- [`models.Card`](models/card.go) — Full card object
- [`models.Set`](models/set.go) — Full set object
- [`models.Ruling`](models/card.go) — Card ruling (date + text)
- [`models.ForeignName`](models/card.go) — Card name in another language
- [`models.Legality`](models/card.go) — Format legality entry
