package query

import (
	"fmt"
	"net/url"
	"strings"
)

type Query struct {
	params []param
}

type param struct {
	key   string
	value string
}

func New() *Query {
	return &Query{}
}

func (q *Query) add(key, value string) *Query {
	q.params = append(q.params, param{key, value})
	return q
}

func (q *Query) Name(name string) *Query             { return q.add("name", name) }
func (q *Query) Layout(layout string) *Query         { return q.add("layout", layout) }
func (q *Query) CMC(cmc float64) *Query              { return q.add("cmc", fmt.Sprintf("%g", cmc)) }
func (q *Query) Colors(c ...string) *Query           { return q.add("colors", strings.Join(c, ",")) }
func (q *Query) ColorIdentity(ci ...string) *Query   { return q.add("colorIdentity", strings.Join(ci, ",")) }
func (q *Query) CardType(t string) *Query            { return q.add("type", t) }
func (q *Query) Supertypes(s ...string) *Query       { return q.add("supertypes", strings.Join(s, ",")) }
func (q *Query) Types(t ...string) *Query            { return q.add("types", strings.Join(t, ",")) }
func (q *Query) Subtypes(s ...string) *Query         { return q.add("subtypes", strings.Join(s, ",")) }
func (q *Query) Rarity(r string) *Query              { return q.add("rarity", r) }
func (q *Query) SetCode(s string) *Query             { return q.add("set", s) }
func (q *Query) SetName(n string) *Query             { return q.add("setName", n) }
func (q *Query) Text(t string) *Query                { return q.add("text", t) }
func (q *Query) Flavor(f string) *Query              { return q.add("flavor", f) }
func (q *Query) Artist(a string) *Query              { return q.add("artist", a) }
func (q *Query) Number(n string) *Query              { return q.add("number", n) }
func (q *Query) Power(p string) *Query               { return q.add("power", p) }
func (q *Query) Toughness(t string) *Query           { return q.add("toughness", t) }
func (q *Query) Loyalty(l int) *Query                { return q.add("loyalty", fmt.Sprintf("%d", l)) }
func (q *Query) Language(l string) *Query            { return q.add("language", l) }
func (q *Query) GameFormat(f string) *Query          { return q.add("gameFormat", f) }
func (q *Query) Legality(l string) *Query            { return q.add("legality", l) }
func (q *Query) OrderBy(f string) *Query             { return q.add("orderBy", f) }
func (q *Query) Random(r bool) *Query                { return q.add("random", fmt.Sprintf("%t", r)) }
func (q *Query) Contains(f string) *Query            { return q.add("contains", f) }
func (q *Query) ID(id string) *Query                 { return q.add("id", id) }
func (q *Query) MultiverseID(id int) *Query          { return q.add("multiverseid", fmt.Sprintf("%d", id)) }
func (q *Query) Block(b string) *Query               { return q.add("block", b) }
func (q *Query) Page(p int) *Query                   { return q.add("page", fmt.Sprintf("%d", p)) }
func (q *Query) PageSize(s int) *Query               { return q.add("pageSize", fmt.Sprintf("%d", s)) }

func (q *Query) Build() string {
	if len(q.params) == 0 {
		return ""
	}
	var parts []string
	for _, p := range q.params {
		k := url.QueryEscape(p.key)
		v := url.QueryEscape(p.value)
		parts = append(parts, fmt.Sprintf("%s=%s", k, v))
	}
	return "?" + strings.Join(parts, "&")
}
