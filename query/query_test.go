package query

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestBuildEmpty(t *testing.T) {
	q := New()
	if got := q.Build(); got != "" {
		t.Fatalf("expected empty string for empty query, got %q", got)
	}
}

func TestChainingReturnsSamePointer(t *testing.T) {
	q := New()
	if q.Name("test") != q {
		t.Fatalf("expected chaining to return same pointer")
	}
}

func TestAllMethodsAndBuild(t *testing.T) {
	q := New()
	q.Name("Dragon")
	q.Layout("normal")
	q.CMC(3.0)
	q.Colors("R", "B")
	q.ColorIdentity("R")
	q.CardType("Creature")
	q.Supertypes("Legendary")
	q.Types("Creature")
	q.Subtypes("Dragon", "Human")
	q.Rarity("Rare")
	q.SetCode("KTK")
	q.SetName("Khans of Tarkir")
	q.Text("flying")
	q.Flavor("flavor text")
	q.Artist("John Avon")
	q.Number("123")
	q.Power("4")
	q.Toughness("4")
	q.Loyalty(3)
	q.Language("en")
	q.GameFormat("Modern")
	q.Legality("Legal")
	q.OrderBy("name")
	q.Random(true)
	q.Contains("imageUrl")
	q.ID("abc123")
	q.MultiverseID(12345)
	q.Block("Khans")
	q.Page(2)
	q.PageSize(50)

	pairs := [][2]string{
		{"name", "Dragon"},
		{"layout", "normal"},
		{"cmc", "3"},
		{"colors", "R,B"},
		{"colorIdentity", "R"},
		{"type", "Creature"},
		{"supertypes", "Legendary"},
		{"types", "Creature"},
		{"subtypes", "Dragon,Human"},
		{"rarity", "Rare"},
		{"set", "KTK"},
		{"setName", "Khans of Tarkir"},
		{"text", "flying"},
		{"flavor", "flavor text"},
		{"artist", "John Avon"},
		{"number", "123"},
		{"power", "4"},
		{"toughness", "4"},
		{"loyalty", "3"},
		{"language", "en"},
		{"gameFormat", "Modern"},
		{"legality", "Legal"},
		{"orderBy", "name"},
		{"random", "true"},
		{"contains", "imageUrl"},
		{"id", "abc123"},
		{"multiverseid", "12345"},
		{"block", "Khans"},
		{"page", "2"},
		{"pageSize", "50"},
	}
	var parts []string
	for _, p := range pairs {
		parts = append(parts, fmt.Sprintf("%s=%s", url.QueryEscape(p[0]), url.QueryEscape(p[1])))
	}
	expected := "?" + strings.Join(parts, "&")
	if got := q.Build(); got != expected {
		t.Fatalf("unexpected query string:\n got: %s\nwant: %s", got, expected)
	}
}

func TestQueryEscaping(t *testing.T) {
	q := New()
	q.Name("Archangel Avacyn")
	expected := "?" + fmt.Sprintf("%s=%s", url.QueryEscape("name"), url.QueryEscape("Archangel Avacyn"))
	if got := q.Build(); got != expected {
		t.Fatalf("escaping mismatch: got %q want %q", got, expected)
	}
}

func TestRandomFalse(t *testing.T) {
	q := New()
	q.Random(false)
	if !strings.Contains(q.Build(), "random=false") {
		t.Fatalf("expected random=false in query")
	}
}
