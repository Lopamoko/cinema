// Package search wraps Meilisearch for the catalog. All writes happen
// through UpsertTitle after a successful DB upsert; all reads happen
// through Search + result hydration in the repository.
package search

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/meilisearch/meilisearch-go"

	"github.com/cinema/catalog-api/internal/catalog"
	"github.com/cinema/catalog-api/internal/config"
)

// Doc is the flattened projection we push to Meilisearch. Smaller than
// catalog.Title so that response envelopes stay under Meilisearch's doc
// size recommendations; the HTTP layer only uses the `id` to hydrate
// from Postgres.
type Doc struct {
	ID              string   `json:"id"`
	Kind            string   `json:"kind"`
	Title           string   `json:"title"`
	TitleNative     string   `json:"titleNative,omitempty"`
	Synopsis        string   `json:"synopsis,omitempty"`
	Genres          []string `json:"genres"`
	ReleaseYear     int      `json:"releaseYear,omitempty"`
	AverageRating   float64  `json:"averageRating,omitempty"`
	PopularityScore float64  `json:"popularityScore"`
	AgeRating       string   `json:"ageRating,omitempty"`
}

type Indexer struct {
	client    meilisearch.ServiceManager
	indexName string
	timeout   time.Duration
}

// New connects + ensures the index exists with the right attribute config.
// Idempotent: called on every boot, diff-applies the settings.
func New(ctx context.Context, cfg config.Meili) (*Indexer, error) {
	client := meilisearch.New(cfg.Host, meilisearch.WithAPIKey(cfg.APIKey))

	// CreateIndex returns a Task that completes async; we block briefly.
	creation, err := client.CreateIndexWithContext(ctx, &meilisearch.IndexConfig{
		Uid:        cfg.IndexName,
		PrimaryKey: "id",
	})
	if err != nil {
		// "Index already exists" is not an error for us.
		if !strings.Contains(err.Error(), "already exists") {
			return nil, fmt.Errorf("meili create index: %w", err)
		}
	} else {
		if _, err := client.WaitForTaskWithContext(ctx, creation.TaskUID, 100*time.Millisecond); err != nil {
			return nil, fmt.Errorf("meili wait create index: %w", err)
		}
	}

	idx := client.Index(cfg.IndexName)
	// Attribute config drives the search quality. Searchable attributes are
	// ordered by weight: a match in title beats a match in synopsis.
	settingsTask, err := idx.UpdateSettingsWithContext(ctx, &meilisearch.Settings{
		SearchableAttributes: []string{"title", "titleNative", "synopsis", "genres"},
		FilterableAttributes: []string{"kind", "genres", "releaseYear", "ageRating"},
		SortableAttributes:   []string{"popularityScore", "averageRating", "releaseYear"},
		RankingRules: []string{
			"words", "typo", "proximity", "attribute", "sort",
			"popularityScore:desc",
			"exactness",
		},
	})
	if err != nil {
		return nil, fmt.Errorf("meili update settings: %w", err)
	}
	if _, err := client.WaitForTaskWithContext(ctx, settingsTask.TaskUID, 100*time.Millisecond); err != nil {
		return nil, fmt.Errorf("meili wait settings: %w", err)
	}

	return &Indexer{
		client:    client,
		indexName: cfg.IndexName,
		timeout:   cfg.Timeout,
	}, nil
}

// UpsertTitles pushes a batch of docs. Caller should pass ≤1000 per call.
func (i *Indexer) UpsertTitles(ctx context.Context, titles []catalog.Title) error {
	if len(titles) == 0 {
		return nil
	}
	docs := make([]Doc, 0, len(titles))
	for _, t := range titles {
		doc := Doc{
			ID:              t.ID,
			Kind:            string(t.Kind),
			Title:           t.Title,
			TitleNative:     t.TitleNative,
			Synopsis:        t.Synopsis,
			Genres:          t.Genres,
			PopularityScore: t.PopularityScore,
			AgeRating:       t.AgeRating,
		}
		if t.ReleaseYear != nil {
			doc.ReleaseYear = *t.ReleaseYear
		}
		if t.AverageRating != nil {
			doc.AverageRating = *t.AverageRating
		}
		docs = append(docs, doc)
	}

	_, err := i.client.Index(i.indexName).AddDocumentsWithContext(ctx, docs)
	if err != nil {
		return fmt.Errorf("meili add docs: %w", err)
	}
	return nil
}

// SearchResult is Meilisearch's paginated response reshaped for our use.
type SearchResult struct {
	IDs            []string
	Hits           int64
	EstimatedTotal int64
}

// Search runs a full-text query with optional filters. The result carries
// only IDs; the HTTP layer hydrates via repo.ByIDs so the Postgres row
// stays the source of truth for payload shape.
func (i *Indexer) Search(ctx context.Context, q string, filter catalog.SearchFilter) (SearchResult, error) {
	limit := int64(filter.Limit)
	if limit <= 0 {
		limit = 20
	}
	offset := int64(filter.Offset)

	req := &meilisearch.SearchRequest{
		Limit:                limit,
		Offset:               offset,
		AttributesToRetrieve: []string{"id"},
	}
	filters := buildFilters(filter)
	if filters != "" {
		req.Filter = filters
	}

	resp, err := i.client.Index(i.indexName).SearchWithContext(ctx, q, req)
	if err != nil {
		return SearchResult{}, fmt.Errorf("meili search: %w", err)
	}

	ids := make([]string, 0, len(resp.Hits))
	for _, h := range resp.Hits {
		// Meilisearch hits are map[string]any with the retrieved attributes.
		if m, ok := h.(map[string]any); ok {
			if id, ok := m["id"].(string); ok && id != "" {
				ids = append(ids, id)
			}
		}
	}
	return SearchResult{IDs: ids, Hits: int64(len(ids)), EstimatedTotal: resp.EstimatedTotalHits}, nil
}

// Health returns true if Meilisearch responds to a version query. The
// meilisearch-go ServiceManager does not expose IsHealthy, so we use
// Version() as a cheap liveness probe.
func (i *Indexer) Health(ctx context.Context) bool {
	_, err := i.client.VersionWithContext(ctx)
	return err == nil
}

// buildFilters composes Meilisearch's filter expression from our struct.
// Empty fields drop out — no filter noise in the generated string.
func buildFilters(f catalog.SearchFilter) string {
	parts := make([]string, 0, 4)
	if f.Kind != "" {
		parts = append(parts, fmt.Sprintf("kind = %q", string(f.Kind)))
	}
	if f.Year != nil {
		parts = append(parts, fmt.Sprintf("releaseYear = %d", *f.Year))
	}
	for _, g := range f.Genres {
		g = strings.TrimSpace(g)
		if g == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("genres = %q", g))
	}
	return strings.Join(parts, " AND ")
}
