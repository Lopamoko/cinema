package workflow

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/cinema/catalog-api/internal/anilist"
	"github.com/cinema/catalog-api/internal/catalog"
	"github.com/cinema/catalog-api/internal/search"
)

// Activities is the side-effectful half of the sync workflow. Constructed
// once by main and registered with the worker — every invocation reuses
// the shared clients / repo.
type Activities struct {
	AniList  *anilist.Client
	Repo     *catalog.Repo
	Indexer  *search.Indexer
	Log      *zap.Logger
}

// FetchAniListPage pulls one page from AniList and maps it into our
// JSON-clean payload shape. Keeping the translator inside the activity
// (not the workflow) lets us evolve AniList's schema without forcing
// replay-incompatible workflow changes.
func (a *Activities) FetchAniListPage(ctx context.Context, pageNum int) (FetchPageResult, error) {
	if a.AniList == nil {
		return FetchPageResult{}, fmt.Errorf("anilist client not wired")
	}
	page, err := a.AniList.FetchPopular(ctx, pageNum, anilist.SortPopularityDesc)
	if err != nil {
		return FetchPageResult{}, err
	}

	payloads := make([]CatalogUpsertPayload, 0, len(page.Media))
	for _, m := range page.Media {
		in := anilist.ToUpsert(m)
		payloads = append(payloads, toPayload(in))
	}

	return FetchPageResult{
		Titles:  payloads,
		HasMore: page.Info.HasNextPage,
	}, nil
}

// UpsertTitles writes the batch to Postgres and pushes the resulting
// rows into Meilisearch. The two halves are independent — a Meili
// failure does not roll back the DB — so we surface per-half counters
// separately.
func (a *Activities) UpsertTitles(ctx context.Context, batch []CatalogUpsertPayload) (UpsertTitlesResult, error) {
	result := UpsertTitlesResult{}
	ids := make([]uuid.UUID, 0, len(batch))
	for _, p := range batch {
		id, err := a.Repo.UpsertTitle(ctx, fromPayload(p))
		if err != nil {
			a.Log.Warn("upsert failed",
				zap.String("external_id", p.ExternalID),
				zap.Error(err),
			)
			continue
		}
		result.Written++
		u, err := uuid.Parse(id)
		if err != nil {
			continue
		}
		ids = append(ids, u)
	}

	if len(ids) == 0 {
		return result, nil
	}
	hydrated, err := a.Repo.ByIDs(ctx, ids)
	if err != nil {
		result.IndexErrors = len(ids)
		a.Log.Warn("hydrate after upsert failed", zap.Error(err))
		return result, nil
	}
	if err := a.Indexer.UpsertTitles(ctx, hydrated); err != nil {
		result.IndexErrors = len(hydrated)
		a.Log.Warn("meili index failed", zap.Error(err))
	}
	return result, nil
}

// toPayload is the catalog.UpsertInput → wire translator. Enum values
// become strings; everything else is a direct copy.
func toPayload(in catalog.UpsertInput) CatalogUpsertPayload {
	people := make([]PersonPayload, 0, len(in.People))
	for _, p := range in.People {
		people = append(people, PersonPayload{
			ExternalSource: p.ExternalSource,
			ExternalID:     p.ExternalID,
			Name:           p.Name,
			PhotoURL:       p.PhotoURL,
			Role:           string(p.Role),
			CharacterName:  p.CharacterName,
			Ord:            p.Ord,
		})
	}
	images := make([]ImagePayload, 0, len(in.Images))
	for _, img := range in.Images {
		images = append(images, ImagePayload{
			Kind: img.Kind, URL: img.URL,
			Width: img.Width, Height: img.Height, Priority: img.Priority,
		})
	}
	return CatalogUpsertPayload{
		ExternalSource:  in.ExternalSource,
		ExternalID:      in.ExternalID,
		Kind:            string(in.Kind),
		Title:           in.Title,
		TitleNative:     in.TitleNative,
		Synopsis:        in.Synopsis,
		ReleaseYear:     in.ReleaseYear,
		RuntimeMinutes:  in.RuntimeMinutes,
		PosterURL:       in.PosterURL,
		BackdropURL:     in.BackdropURL,
		AverageRating:   in.AverageRating,
		PopularityScore: in.PopularityScore,
		Status:          string(in.Status),
		AgeRating:       in.AgeRating,
		EpisodeCount:    in.EpisodeCount,
		SeasonCount:     in.SeasonCount,
		Genres:          in.Genres,
		People:          people,
		Images:          images,
		Metadata:        in.Metadata,
	}
}

func fromPayload(p CatalogUpsertPayload) catalog.UpsertInput {
	people := make([]catalog.UpsertPerson, 0, len(p.People))
	for _, x := range p.People {
		people = append(people, catalog.UpsertPerson{
			ExternalSource: x.ExternalSource,
			ExternalID:     x.ExternalID,
			Name:           x.Name,
			PhotoURL:       x.PhotoURL,
			Role:           catalog.PersonRole(x.Role),
			CharacterName:  x.CharacterName,
			Ord:            x.Ord,
		})
	}
	images := make([]catalog.Image, 0, len(p.Images))
	for _, img := range p.Images {
		images = append(images, catalog.Image{
			Kind: img.Kind, URL: img.URL,
			Width: img.Width, Height: img.Height, Priority: img.Priority,
		})
	}
	return catalog.UpsertInput{
		ExternalSource:  p.ExternalSource,
		ExternalID:      p.ExternalID,
		Kind:            catalog.Kind(p.Kind),
		Title:           p.Title,
		TitleNative:     p.TitleNative,
		Synopsis:        p.Synopsis,
		ReleaseYear:     p.ReleaseYear,
		RuntimeMinutes:  p.RuntimeMinutes,
		PosterURL:       p.PosterURL,
		BackdropURL:     p.BackdropURL,
		AverageRating:   p.AverageRating,
		PopularityScore: p.PopularityScore,
		Status:          catalog.Status(p.Status),
		AgeRating:       p.AgeRating,
		EpisodeCount:    p.EpisodeCount,
		SeasonCount:     p.SeasonCount,
		Genres:          p.Genres,
		People:          people,
		Images:          images,
		Metadata:        p.Metadata,
	}
}
