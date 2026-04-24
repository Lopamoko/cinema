package anilist_test

import (
	"strings"
	"testing"

	"github.com/cinema/catalog-api/internal/anilist"
	"github.com/cinema/catalog-api/internal/catalog"
)

func ptr[T any](v T) *T { return &v }

func TestToUpsert_MoviePrefersEnglishTitle(t *testing.T) {
	media := anilist.Media{
		ID:     100,
		Format: "MOVIE",
		Title: anilist.MediaTitle{
			Romaji:  "Kimi no Na wa",
			English: "Your Name",
			Native:  "君の名は。",
		},
		Genres:       []string{"Drama", "Romance"},
		SeasonYear:   ptr(2016),
		Duration:     ptr(107),
		AverageScore: ptr(85),
		Popularity:   ptr(500_000),
		Status:       "FINISHED",
		CoverImage:   anilist.CoverImage{Large: "https://img/poster.jpg"},
	}

	in := anilist.ToUpsert(media)

	if in.Title != "Your Name" {
		t.Fatalf("expected English title, got %q", in.Title)
	}
	if in.Kind != catalog.KindMovie {
		t.Fatalf("MOVIE format should map to KindMovie, got %q", in.Kind)
	}
	if in.Status != catalog.StatusReleased {
		t.Fatalf("FINISHED → released, got %q", in.Status)
	}
	if in.AverageRating == nil || *in.AverageRating != 8.5 {
		t.Fatalf("expected rating 8.5 (from score 85), got %v", in.AverageRating)
	}
	if in.PopularityScore <= 0 {
		t.Fatalf("expected popularity score > 0")
	}
	if len(in.Genres) != 2 {
		t.Fatalf("expected 2 genres, got %v", in.Genres)
	}
	// Slugs must be lowercase kebab.
	for _, g := range in.Genres {
		if g != strings.ToLower(g) || strings.Contains(g, " ") {
			t.Fatalf("genre %q not normalized", g)
		}
	}
	if in.PosterURL != "https://img/poster.jpg" {
		t.Fatalf("poster URL lost: %q", in.PosterURL)
	}
}

func TestToUpsert_SeriesDefaultsToAnimeKind(t *testing.T) {
	for _, fmt := range []string{"TV", "OVA", "ONA", "SPECIAL", "TV_SHORT"} {
		m := anilist.Media{ID: 1, Format: fmt, Title: anilist.MediaTitle{Romaji: "X"}}
		in := anilist.ToUpsert(m)
		if in.Kind != catalog.KindAnime {
			t.Fatalf("%s should be KindAnime, got %q", fmt, in.Kind)
		}
	}
}

func TestToUpsert_StripsHTMLFromSynopsis(t *testing.T) {
	m := anilist.Media{
		ID:     1,
		Format: "TV",
		Title:  anilist.MediaTitle{Romaji: "X"},
		Description: "In a world <b>long</b> forgotten,<br>heroes rise.<i>Again.</i>",
	}
	in := anilist.ToUpsert(m)
	if strings.Contains(in.Synopsis, "<") {
		t.Fatalf("HTML tags not stripped: %q", in.Synopsis)
	}
	if !strings.Contains(in.Synopsis, "heroes rise") {
		t.Fatalf("body lost: %q", in.Synopsis)
	}
}

func TestToUpsert_MergesPeopleOrdered(t *testing.T) {
	m := anilist.Media{
		ID:     1,
		Format: "TV",
		Title:  anilist.MediaTitle{Romaji: "X"},
		Studios: anilist.StudioConnection{Nodes: []anilist.Studio{
			{ID: 10, Name: "Studio A"}, {ID: 11, Name: "Studio B"},
		}},
		Staff: anilist.StaffConnection{Edges: []anilist.StaffEdge{
			{Role: "Director", Node: anilist.Person{ID: 1, Name: anilist.PersonName{Full: "Alice"}}},
			{Role: "Original Music Composer", Node: anilist.Person{ID: 2, Name: anilist.PersonName{Full: "Bob"}}},
			{Role: "Key Animation", Node: anilist.Person{ID: 3, Name: anilist.PersonName{Full: "Ignored"}}},
		}},
		Characters: anilist.CharacterConn{Edges: []anilist.CharacterEdge{
			{
				Role: "MAIN",
				Node: anilist.Person{ID: 50, Name: anilist.PersonName{Full: "Hero"}},
				VoiceActors: []anilist.Person{
					{ID: 60, Name: anilist.PersonName{Full: "Voice1"}},
				},
			},
		}},
	}
	in := anilist.ToUpsert(m)

	var studios, directors, composers, voices int
	for _, p := range in.People {
		switch p.Role {
		case catalog.RoleStudio:
			studios++
		case catalog.RoleDirector:
			directors++
		case catalog.RoleComposer:
			composers++
		case catalog.RoleVoice:
			voices++
		}
	}
	if studios != 2 || directors != 1 || composers != 1 || voices != 1 {
		t.Fatalf("wrong role counts: studios=%d dir=%d comp=%d voice=%d",
			studios, directors, composers, voices)
	}
}

func TestToUpsert_AdultFlagSetsAgeRating(t *testing.T) {
	m := anilist.Media{
		ID: 1, Format: "TV",
		Title:   anilist.MediaTitle{Romaji: "X"},
		IsAdult: true,
	}
	in := anilist.ToUpsert(m)
	if in.AgeRating != "18+" {
		t.Fatalf("expected 18+ for adult, got %q", in.AgeRating)
	}
}

func TestToUpsert_NoDataLeavesSaneDefaults(t *testing.T) {
	m := anilist.Media{ID: 42, Format: "TV", Title: anilist.MediaTitle{Romaji: "X"}}
	in := anilist.ToUpsert(m)
	if in.ExternalSource != "anilist" || in.ExternalID != "42" {
		t.Fatalf("identity fields: src=%q id=%q", in.ExternalSource, in.ExternalID)
	}
	if in.AverageRating != nil {
		t.Fatalf("missing score should produce nil rating")
	}
	if in.PopularityScore != 0 {
		t.Fatalf("missing popularity should produce 0 score, got %v", in.PopularityScore)
	}
}
