package anilist

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/cinema/catalog-api/internal/catalog"
)

const sourceName = "anilist"

// ToUpsert converts an AniList Media object into the UpsertInput the
// catalog repo expects. The translator is pure — no network, no I/O —
// so tests can run over canned fixtures without mocking HTTP.
func ToUpsert(m Media) catalog.UpsertInput {
	in := catalog.UpsertInput{
		ExternalSource: sourceName,
		ExternalID:     strconv.Itoa(m.ID),
		Kind:           kindFromFormat(m.Format),
		Title:          bestTitle(m.Title),
		TitleNative:    m.Title.Native,
		Synopsis:       cleanSynopsis(m.Description),
		ReleaseYear:    m.SeasonYear,
		RuntimeMinutes: m.Duration,
		PosterURL:      m.CoverImage.Large,
		BackdropURL:    m.BannerImage,
		AverageRating:  avg10(m.AverageScore),
		PopularityScore: popularityScore(m),
		Status:          statusFromAniList(m.Status),
		AgeRating:       ageRatingFromFlags(m),
		EpisodeCount:    m.Episodes,
		Genres:          lowercase(m.Genres),
		Metadata: map[string]any{
			"anilist_id":      m.ID,
			"mal_id":          m.IDMal,
			"anilist_format":  m.Format,
			"color_palette":   m.CoverImage.Color,
			"top_tags":        topTags(m.Tags, 8),
		},
	}

	in.People = mergePeople(m)
	in.Images = []catalog.Image{}
	if m.CoverImage.Large != "" {
		in.Images = append(in.Images, catalog.Image{
			Kind: "poster", URL: m.CoverImage.Large, Priority: 0,
		})
	}
	if m.BannerImage != "" {
		in.Images = append(in.Images, catalog.Image{
			Kind: "backdrop", URL: m.BannerImage, Priority: 0,
		})
	}
	return in
}

// bestTitle prefers the English title when AniList provides one; falls
// back to Romaji, then Native. Keeps display consistent with most
// streaming services.
func bestTitle(t MediaTitle) string {
	if t.English != "" {
		return t.English
	}
	if t.Romaji != "" {
		return t.Romaji
	}
	return t.Native
}

// kindFromFormat maps AniList's MediaFormat enum to our Kind. AniList
// returns ANIME for type but format distinguishes movies from series.
func kindFromFormat(f string) catalog.Kind {
	switch strings.ToUpper(f) {
	case "MOVIE":
		return catalog.KindMovie
	default:
		// TV, TV_SHORT, OVA, ONA, SPECIAL all render as "anime" for UI.
		return catalog.KindAnime
	}
}

func statusFromAniList(s string) catalog.Status {
	switch strings.ToUpper(s) {
	case "FINISHED":
		return catalog.StatusReleased
	case "RELEASING":
		return catalog.StatusAiring
	case "NOT_YET_RELEASED":
		return catalog.StatusUpcoming
	case "CANCELLED":
		return catalog.StatusCancelled
	case "HIATUS":
		return catalog.StatusHiatus
	default:
		return ""
	}
}

// avg10 converts AniList's 0-100 score to a 0.0-10.0 rating. Returns nil
// pointer when the score is missing so the UI can render em-dash.
func avg10(score *int) *float64 {
	if score == nil {
		return nil
	}
	v := float64(*score) / 10.0
	return &v
}

// popularityScore normalizes AniList's raw popularity (viewer count) into
// our 0-100-ish bucket so cross-source ranking is comparable. We clamp
// log10(popularity) to a sensible range — a show with 1M+ viewers gets
// ~60 here, aligned with Meilisearch's sort field ceiling.
func popularityScore(m Media) float64 {
	if m.Popularity == nil || *m.Popularity <= 0 {
		return 0
	}
	// Cheap log-ish scale without pulling math: rank * 10.
	n := *m.Popularity
	switch {
	case n >= 1_000_000:
		return 60 + float64(n)/1_000_000 // room to grow for mega hits
	case n >= 100_000:
		return 40 + float64(n-100_000)/45_000
	case n >= 10_000:
		return 20 + float64(n-10_000)/4_500
	default:
		return float64(n) / 500
	}
}

func ageRatingFromFlags(m Media) string {
	if m.IsAdult {
		return "18+"
	}
	// Could be smarter (PG, TV-14, ...) when we add content-rating tags.
	return ""
}

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)
var whitespaceRe = regexp.MustCompile(`\s+`)

// cleanSynopsis strips AniList's inline HTML (<br>, <i>, etc.) and
// collapses whitespace. The UI renders plain text.
func cleanSynopsis(s string) string {
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "<br />", "\n")
	s = htmlTagRe.ReplaceAllString(s, "")
	s = whitespaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func lowercase(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		v = strings.ToLower(strings.TrimSpace(v))
		if v == "" {
			continue
		}
		// Normalize "slice of life" → "slice-of-life" for stable slugs.
		v = strings.ReplaceAll(v, " ", "-")
		out = append(out, v)
	}
	return out
}

// mergePeople flattens studios + staff + character voice actors into a
// single ordered slice. Order reflects what a Detail page header wants:
// studios first, then key staff (director/writer from roles), then voice
// cast.
func mergePeople(m Media) []catalog.UpsertPerson {
	people := make([]catalog.UpsertPerson, 0, 16)

	for i, s := range m.Studios.Nodes {
		people = append(people, catalog.UpsertPerson{
			ExternalSource: sourceName,
			ExternalID:     "studio-" + strconv.Itoa(s.ID),
			Name:           s.Name,
			Role:           catalog.RoleStudio,
			Ord:            i,
		})
	}

	for i, edge := range m.Staff.Edges {
		role := staffRole(edge.Role)
		if role == "" {
			continue
		}
		people = append(people, catalog.UpsertPerson{
			ExternalSource: sourceName,
			ExternalID:     "staff-" + strconv.Itoa(edge.Node.ID),
			Name:           edge.Node.Name.Full,
			PhotoURL:       edge.Node.Image.Large,
			Role:           role,
			Ord:            i,
		})
	}

	for i, edge := range m.Characters.Edges {
		character := edge.Node.Name.Full
		for j, va := range edge.VoiceActors {
			people = append(people, catalog.UpsertPerson{
				ExternalSource: sourceName,
				ExternalID:     "va-" + strconv.Itoa(va.ID),
				Name:           va.Name.Full,
				PhotoURL:       va.Image.Large,
				Role:           catalog.RoleVoice,
				CharacterName:  character,
				Ord:            i*10 + j,
			})
		}
	}
	return people
}

// staffRole maps AniList staff "role" strings (free-form) to our enum.
// Returning "" skips the entry — better than inventing a role.
func staffRole(raw string) catalog.PersonRole {
	lc := strings.ToLower(raw)
	switch {
	case strings.Contains(lc, "director"):
		return catalog.RoleDirector
	case strings.Contains(lc, "writer") || strings.Contains(lc, "script") || strings.Contains(lc, "storyboard"):
		return catalog.RoleWriter
	case strings.Contains(lc, "composer") || strings.Contains(lc, "music"):
		return catalog.RoleComposer
	case strings.Contains(lc, "producer"):
		return catalog.RoleProducer
	default:
		return ""
	}
}

func topTags(tags []MediaTag, n int) []string {
	out := make([]string, 0, n)
	for i, t := range tags {
		if i >= n {
			break
		}
		out = append(out, t.Name)
	}
	return out
}
