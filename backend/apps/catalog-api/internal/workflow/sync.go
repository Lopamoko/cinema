package workflow

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	actFetchAniListPage = "FetchAniListPage"
	actUpsertTitles     = "UpsertTitles"
)

// CatalogSyncWorkflow pulls pages of popular anime from AniList and
// upserts them into the catalog. One page per activity invocation so
// Temporal can retry each page independently — a transient HTTP error
// on page 7 doesn't roll back pages 1-6.
//
// Activities handle both persistence and Meilisearch indexing; the
// workflow stays as a thin orchestrator that knows nothing about
// HTTP, SQL, or Meili.
func CatalogSyncWorkflow(ctx workflow.Context, in SyncAniListInput) (SyncReport, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 5 * time.Minute,
		HeartbeatTimeout:    1 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    5 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    1 * time.Minute,
			MaximumAttempts:    5,
		},
	})

	logger := workflow.GetLogger(ctx)
	report := SyncReport{}

	maxPages := in.MaxPages
	if maxPages <= 0 {
		maxPages = 10
	}

	for page := 1; page <= maxPages; page++ {
		var fetched FetchPageResult
		if err := workflow.ExecuteActivity(ctx, actFetchAniListPage, page).Get(ctx, &fetched); err != nil {
			// Transient errors have already been retried inside Temporal's
			// backoff; if we're here it is worth stopping rather than
			// hammering. Previous pages still persisted.
			logger.Warn("fetch page failed; ending sync", "page", page, "error", err)
			break
		}
		if len(fetched.Titles) == 0 {
			break
		}
		report.Pages++

		var upserted UpsertTitlesResult
		if err := workflow.ExecuteActivity(ctx, actUpsertTitles, fetched.Titles).Get(ctx, &upserted); err != nil {
			logger.Warn("upsert failed; ending sync", "page", page, "error", err)
			break
		}
		report.TitlesUpsert += upserted.Written
		report.IndexErrors += upserted.IndexErrors

		if !fetched.HasMore {
			break
		}

		// AniList docs recommend ≤1 req/s for unauthenticated clients.
		// The sleep is in virtual time inside Temporal, so tests run fast.
		_ = workflow.Sleep(ctx, 1500*time.Millisecond)
	}

	logger.Info("catalog sync complete",
		"pages", report.Pages,
		"titles", report.TitlesUpsert,
		"indexErrors", report.IndexErrors,
	)
	return report, nil
}

// FetchPageResult is the serialized payload exchanged between the
// FetchAniListPage activity and the workflow. Using our own struct
// (instead of anilist.Page) keeps workflow replay deterministic across
// AniList schema changes.
type FetchPageResult struct {
	Titles  []CatalogUpsertPayload `json:"titles"`
	HasMore bool                   `json:"hasMore"`
}

// CatalogUpsertPayload mirrors catalog.UpsertInput but stays JSON-clean:
// no enum types, just strings the activity reconstructs.
type CatalogUpsertPayload struct {
	ExternalSource  string            `json:"externalSource"`
	ExternalID      string            `json:"externalId"`
	Kind            string            `json:"kind"`
	Title           string            `json:"title"`
	TitleNative     string            `json:"titleNative,omitempty"`
	Synopsis        string            `json:"synopsis,omitempty"`
	ReleaseYear     *int              `json:"releaseYear,omitempty"`
	RuntimeMinutes  *int              `json:"runtimeMinutes,omitempty"`
	PosterURL       string            `json:"posterUrl,omitempty"`
	BackdropURL     string            `json:"backdropUrl,omitempty"`
	AverageRating   *float64          `json:"averageRating,omitempty"`
	PopularityScore float64           `json:"popularityScore"`
	Status          string            `json:"status,omitempty"`
	AgeRating       string            `json:"ageRating,omitempty"`
	EpisodeCount    *int              `json:"episodeCount,omitempty"`
	SeasonCount     *int              `json:"seasonCount,omitempty"`
	Genres          []string          `json:"genres,omitempty"`
	People          []PersonPayload   `json:"people,omitempty"`
	Images          []ImagePayload    `json:"images,omitempty"`
	Metadata        map[string]any    `json:"metadata,omitempty"`
}

type PersonPayload struct {
	ExternalSource string `json:"externalSource"`
	ExternalID     string `json:"externalId"`
	Name           string `json:"name"`
	PhotoURL       string `json:"photoUrl,omitempty"`
	Role           string `json:"role"`
	CharacterName  string `json:"characterName,omitempty"`
	Ord            int    `json:"ord"`
}

type ImagePayload struct {
	Kind     string `json:"kind"`
	URL      string `json:"url"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
	Priority int    `json:"priority"`
}

type UpsertTitlesResult struct {
	Written     int `json:"written"`
	IndexErrors int `json:"indexErrors"`
}
