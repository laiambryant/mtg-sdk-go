package models

type Ruling struct {
	Date string `json:"date"`
	Text string `json:"text"`
}

type ForeignName struct {
	Name         string `json:"name"`
	Language     string `json:"language"`
	MultiverseID *int   `json:"multiverseid,omitempty"`
}

type Legality struct {
	Format   string `json:"format"`
	Legality string `json:"legality"`
}

type Card struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Names         []string      `json:"names,omitempty"`
	ManaCost      *string       `json:"manaCost,omitempty"`
	CMC           *float64      `json:"cmc,omitempty"`
	Colors        []string      `json:"colors,omitempty"`
	ColorIdentity []string      `json:"colorIdentity,omitempty"`
	Type          string        `json:"type"`
	Supertypes    []string      `json:"supertypes,omitempty"`
	Types         []string      `json:"types,omitempty"`
	Subtypes      []string      `json:"subtypes,omitempty"`
	Rarity        string        `json:"rarity"`
	Set           string        `json:"set"`
	SetName       string        `json:"setName"`
	Text          *string       `json:"text,omitempty"`
	Flavor        *string       `json:"flavor,omitempty"`
	Artist        string        `json:"artist"`
	Number        *string       `json:"number,omitempty"`
	Power         *string       `json:"power,omitempty"`
	Toughness     *string       `json:"toughness,omitempty"`
	Loyalty       *string       `json:"loyalty,omitempty"`
	Layout        string        `json:"layout"`
	MultiverseID  *int          `json:"multiverseid,omitempty"`
	ImageURL      *string       `json:"imageUrl,omitempty"`
	Watermark     *string       `json:"watermark,omitempty"`
	Border        *string       `json:"border,omitempty"`
	Timeshifted   *bool         `json:"timeshifted,omitempty"`
	Hand          *int          `json:"hand,omitempty"`
	Life          *int          `json:"life,omitempty"`
	Reserved      *bool         `json:"reserved,omitempty"`
	ReleaseDate   *string       `json:"releaseDate,omitempty"`
	Starter       *bool         `json:"starter,omitempty"`
	Rulings       []Ruling      `json:"rulings,omitempty"`
	ForeignNames  []ForeignName `json:"foreignNames,omitempty"`
	Printings     []string      `json:"printings,omitempty"`
	OriginalText  *string       `json:"originalText,omitempty"`
	OriginalType  *string       `json:"originalType,omitempty"`
	Legalities    []Legality    `json:"legalities,omitempty"`
	Source        *string       `json:"source,omitempty"`
}
