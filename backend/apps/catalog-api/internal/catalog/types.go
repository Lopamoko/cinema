// Package catalog holds the domain entities and repository for
// externally-sourced film / series / anime metadata.
package catalog

import "time"

type Kind string

const (
	KindMovie  Kind = "movie"
	KindSeries Kind = "series"
	KindAnime  Kind = "anime"
)

type Status string

const (
	StatusReleased  Status = "released"
	StatusAiring    Status = "airing"
	StatusUpcoming  Status = "upcoming"
	StatusCancelled Status = "cancelled"
	StatusHiatus    Status = "hiatus"
)

type PersonRole string

const (
	RoleDirector PersonRole = "director"
	RoleWriter   PersonRole = "writer"
	RoleActor    PersonRole = "actor"
	RoleVoice    PersonRole = "voice"
	RoleProducer PersonRole = "producer"
	RoleComposer PersonRole = "composer"
	RoleStudio   PersonRole = "studio"
	RoleNarrator PersonRole = "narrator"
)

// Title is the canonical catalog entry, joined with denormalized
// genre slugs for HTTP responses. Nil pointers indicate "unknown"
// from the upstream source — the UI renders em-dash.
type Title struct {
	ID              string
	ExternalSource  string
	ExternalID      string
	Kind            Kind
	Title           string
	TitleNative     string
	Synopsis        string
	ReleaseYear     *int
	RuntimeMinutes  *int
	PosterURL       string
	BackdropURL     string
	AverageRating   *float64
	PopularityScore float64
	Status          Status
	AgeRating       string
	EpisodeCount    *int
	SeasonCount     *int
	Genres          []string
	Metadata        map[string]any
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// TitleDetail extends Title with the fields that only Detail pages need.
type TitleDetail struct {
	Title
	People []TitleCredit
	Images []Image
}

type TitleCredit struct {
	PersonID      string
	Name          string
	PhotoURL      string
	Role          PersonRole
	CharacterName string
	Ord           int
}

type Image struct {
	Kind     string
	URL      string
	Width    int
	Height   int
	Priority int
}

// UpsertInput mirrors Title for writes. The repository promotes this
// into the right sequence of INSERT ... ON CONFLICT UPDATE statements.
type UpsertInput struct {
	ExternalSource  string
	ExternalID      string
	Kind            Kind
	Title           string
	TitleNative     string
	Synopsis        string
	ReleaseYear     *int
	RuntimeMinutes  *int
	PosterURL       string
	BackdropURL     string
	AverageRating   *float64
	PopularityScore float64
	Status          Status
	AgeRating       string
	EpisodeCount    *int
	SeasonCount     *int
	Genres          []string
	People          []UpsertPerson
	Images          []Image
	Metadata        map[string]any
}

type UpsertPerson struct {
	ExternalSource string
	ExternalID     string
	Name           string
	PhotoURL       string
	Role           PersonRole
	CharacterName  string
	Ord            int
}

// SearchFilter narrows a search query before Meilisearch scoring. Empty
// fields mean "no filter on this dimension".
type SearchFilter struct {
	Kind   Kind
	Genres []string
	Year   *int
	Limit  int
	Offset int
}
