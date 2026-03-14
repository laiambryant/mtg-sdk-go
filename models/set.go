package models

import "encoding/json"

type Set struct {
	Code               string          `json:"code"`
	Name               string          `json:"name"`
	Type               string          `json:"type"`
	Border             *string         `json:"border,omitempty"`
	Block              *string         `json:"block,omitempty"`
	GathererCode       *string         `json:"gathererCode,omitempty"`
	OldCode            *string         `json:"oldCode,omitempty"`
	MagicCardsInfoCode *string         `json:"magicCardsInfoCode,omitempty"`
	ReleaseDate        *string         `json:"releaseDate,omitempty"`
	OnlineOnly         *bool           `json:"onlineOnly,omitempty"`
	Booster            json.RawMessage `json:"booster,omitempty"`
	MKMID              *int            `json:"mkm_id,omitempty"`
	MKMName            *string         `json:"mkm_name,omitempty"`
}
