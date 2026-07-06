package models

import (
	"encoding/json"
	"testing"
)

func TestCardJSONRoundTrip(t *testing.T) {
	cmc := 3.0
	manaCost := "{2}{W}"
	text := "Flying"
	mid := 12345
	imageURL := "http://example.com/card.jpg"
	input := Card{
		ID:            "abc",
		Name:          "Angel",
		ManaCost:      &manaCost,
		CMC:           &cmc,
		Colors:        []string{"White"},
		ColorIdentity: []string{"W"},
		Type:          "Creature — Angel",
		Supertypes:    []string{"Legendary"},
		Types:         []string{"Creature"},
		Subtypes:      []string{"Angel"},
		Rarity:        "Rare",
		Set:           "M10",
		SetName:       "Magic 2010",
		Text:          &text,
		Layout:        "normal",
		MultiverseID:  &mid,
		ImageURL:      &imageURL,
		Rulings: []Ruling{
			{Date: "2020-01-01", Text: "This is a ruling."},
		},
		ForeignNames: []ForeignName{
			{Name: "Ange", Language: "French", MultiverseID: &mid},
		},
		Printings: []string{"M10", "M11"},
		Legalities: []Legality{
			{Format: "Modern", Legality: "Legal"},
		},
	}
	data, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got Card
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.ID != input.ID || got.Name != input.Name || got.Rarity != input.Rarity {
		t.Fatalf("card fields mismatch: %+v", got)
	}
	if len(got.Rulings) != 1 || got.Rulings[0].Date != "2020-01-01" {
		t.Fatalf("rulings mismatch: %+v", got.Rulings)
	}
	if len(got.ForeignNames) != 1 || got.ForeignNames[0].Language != "French" {
		t.Fatalf("foreign names mismatch: %+v", got.ForeignNames)
	}
	if len(got.Legalities) != 1 || got.Legalities[0].Format != "Modern" {
		t.Fatalf("legalities mismatch: %+v", got.Legalities)
	}
}

func TestSetJSONRoundTrip(t *testing.T) {
	block := "Ravnica"
	gathererCode := "RAV"
	input := Set{
		Code:         "RAV",
		Name:         "Ravnica: City of Guilds",
		Type:         "expansion",
		Block:        &block,
		GathererCode: &gathererCode,
	}
	data, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got Set
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.Code != input.Code || got.Name != input.Name || got.Type != input.Type {
		t.Fatalf("set fields mismatch: %+v", got)
	}
	if got.Block == nil || *got.Block != block {
		t.Fatalf("block mismatch: %+v", got.Block)
	}
}

func TestForeignNameNoMultiverseID(t *testing.T) {
	fn := ForeignName{Name: "Test", Language: "de"}
	data, err := json.Marshal(fn)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	var got ForeignName
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if got.MultiverseID != nil {
		t.Fatalf("expected nil MultiverseID, got %v", got.MultiverseID)
	}
}
