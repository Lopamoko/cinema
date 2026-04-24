package catalog_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cinema/catalog-api/internal/catalog"
	"github.com/cinema/catalog-api/internal/config"
	"github.com/cinema/catalog-api/internal/db"
)

// openPool connects to the dev Postgres or skips.
func openPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("CATALOG_API_PG_DSN")
	if dsn == "" {
		dsn = "postgres://cinema:cinema_dev@localhost:58432/cinema?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pool, err := db.Open(ctx, config.DB{
		DSN: dsn, MaxConns: 3, MinConns: 1,
		MaxConnLifetime: 10 * time.Minute, ConnectTimeout: 2 * time.Second,
	})
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	return pool
}

func ptr[T any](v T) *T { return &v }

// uniqueExternalID returns a value that won't collide with prior test
// runs or concurrent invocations.
func uniqueExternalID(prefix string) string {
	return prefix + "-" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
}

func TestRepo_UpsertTitle_HappyPath(t *testing.T) {
	pool := openPool(t)
	defer pool.Close()

	repo := catalog.NewRepo(pool)
	extID := uniqueExternalID("anilist-test")

	input := catalog.UpsertInput{
		ExternalSource:  "anilist",
		ExternalID:      extID,
		Kind:            catalog.KindAnime,
		Title:           "Test Anime",
		TitleNative:     "テスト",
		Synopsis:        "Heroes gather and tests pass.",
		ReleaseYear:     ptr(2026),
		AverageRating:   ptr(8.2),
		PopularityScore: 42.5,
		Status:          catalog.StatusReleased,
		Genres:          []string{"action", "slice-of-life"},
		People: []catalog.UpsertPerson{
			{
				ExternalSource: "anilist",
				ExternalID:     "studio-" + extID,
				Name:           "Test Studio",
				Role:           catalog.RoleStudio,
				Ord:            0,
			},
		},
		Images: []catalog.Image{
			{Kind: "poster", URL: "https://example/test-" + extID + ".jpg", Priority: 0},
		},
		Metadata: map[string]any{"anilist_id": 1001},
	}

	id, err := repo.UpsertTitle(context.Background(), input)
	if err != nil {
		t.Fatalf("UpsertTitle: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_titles WHERE id = $1`, id)
	})

	// Verify Get returns the denormalized view.
	uid, _ := uuid.Parse(id)
	got, err := repo.Get(context.Background(), uid)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != "Test Anime" || got.TitleNative != "テスト" {
		t.Fatalf("title round-trip: %+v", got)
	}
	if len(got.Genres) != 2 {
		t.Fatalf("genres: %v", got.Genres)
	}
	if got.Kind != catalog.KindAnime {
		t.Fatalf("kind: %s", got.Kind)
	}

	// Detail has credits + images.
	detail, err := repo.GetDetail(context.Background(), uid)
	if err != nil {
		t.Fatalf("GetDetail: %v", err)
	}
	if len(detail.People) != 1 || detail.People[0].Role != catalog.RoleStudio {
		t.Fatalf("people: %+v", detail.People)
	}
	if len(detail.Images) != 1 || detail.Images[0].Kind != "poster" {
		t.Fatalf("images: %+v", detail.Images)
	}
}

func TestRepo_UpsertTitle_IdempotentOnRetry(t *testing.T) {
	pool := openPool(t)
	defer pool.Close()

	repo := catalog.NewRepo(pool)
	extID := uniqueExternalID("anilist-idem")

	input := catalog.UpsertInput{
		ExternalSource: "anilist", ExternalID: extID,
		Kind: catalog.KindAnime, Title: "Idempotent",
		PopularityScore: 10,
		Genres:          []string{"drama"},
	}
	id1, err := repo.UpsertTitle(context.Background(), input)
	if err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_titles WHERE id = $1`, id1)
	})

	// Second call with updated fields should return the same id and
	// apply the new title.
	input.Title = "Idempotent Updated"
	input.Genres = []string{"drama", "comedy"}
	id2, err := repo.UpsertTitle(context.Background(), input)
	if err != nil {
		t.Fatalf("second upsert: %v", err)
	}
	if id1 != id2 {
		t.Fatalf("id changed across upserts: %s vs %s", id1, id2)
	}
	uid, _ := uuid.Parse(id1)
	got, _ := repo.Get(context.Background(), uid)
	if got.Title != "Idempotent Updated" || len(got.Genres) != 2 {
		t.Fatalf("update not applied: %+v", got)
	}
}

func TestRepo_FeaturedSortsByPopularityDesc(t *testing.T) {
	pool := openPool(t)
	defer pool.Close()

	repo := catalog.NewRepo(pool)
	prefix := uniqueExternalID("featured")
	ids := make([]string, 0, 3)
	for i, score := range []float64{10, 50, 30} {
		id, err := repo.UpsertTitle(context.Background(), catalog.UpsertInput{
			ExternalSource:  "anilist",
			ExternalID:      prefix + "-" + string(rune('a'+i)),
			Kind:            catalog.KindAnime,
			Title:           "Feat",
			PopularityScore: score,
		})
		if err != nil {
			t.Fatalf("seed: %v", err)
		}
		ids = append(ids, id)
	}
	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = pool.Exec(context.Background(), `DELETE FROM catalog_titles WHERE id = $1`, id)
		}
	})

	// Filter by our extID prefix via post-query — Featured returns
	// globally-top titles; we just assert the 50-score one precedes the
	// 30-score one of our seeded trio.
	top, err := repo.Featured(context.Background(), catalog.KindAnime, 500)
	if err != nil {
		t.Fatalf("Featured: %v", err)
	}
	posOf := func(id string) int {
		for i, t := range top {
			if t.ID == id {
				return i
			}
		}
		return -1
	}
	if posOf(ids[1]) < 0 || posOf(ids[2]) < 0 {
		t.Skip("seeded rows not in top-500; upstream catalog is larger — retry with a clean DB")
	}
	if posOf(ids[1]) >= posOf(ids[2]) {
		t.Fatalf("expected score=50 before score=30, got positions %d and %d",
			posOf(ids[1]), posOf(ids[2]))
	}
}
