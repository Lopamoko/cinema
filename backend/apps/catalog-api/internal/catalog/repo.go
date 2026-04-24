package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("catalog: title not found")

// Repo owns all SQL for the catalog domain. Writes flow through UpsertTitle
// which is idempotent — safe to retry after a failed sync pass.
type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// UpsertTitle writes or updates a catalog_titles row plus its associated
// genres, people, and images. One transaction per title — a crash mid-batch
// leaves the catalog consistent, never half-updated.
func (r *Repo) UpsertTitle(ctx context.Context, in UpsertInput) (string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	meta, err := json.Marshal(in.Metadata)
	if err != nil {
		return "", fmt.Errorf("marshal metadata: %w", err)
	}

	var id uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO catalog_titles (
			external_source, external_id, kind, title, title_native, synopsis,
			release_year, runtime_minutes, poster_url, backdrop_url,
			average_rating, popularity_score, status, age_rating,
			episode_count, season_count, metadata
		) VALUES ($1,$2,$3::catalog_kind,$4,$5,$6,$7,$8,$9,$10,$11,$12,
		         NULLIF($13,'')::catalog_status,$14,$15,$16,$17)
		ON CONFLICT (external_source, external_id) DO UPDATE SET
			kind             = EXCLUDED.kind,
			title            = EXCLUDED.title,
			title_native     = EXCLUDED.title_native,
			synopsis         = EXCLUDED.synopsis,
			release_year     = EXCLUDED.release_year,
			runtime_minutes  = EXCLUDED.runtime_minutes,
			poster_url       = EXCLUDED.poster_url,
			backdrop_url     = EXCLUDED.backdrop_url,
			average_rating   = EXCLUDED.average_rating,
			popularity_score = EXCLUDED.popularity_score,
			status           = EXCLUDED.status,
			age_rating       = EXCLUDED.age_rating,
			episode_count    = EXCLUDED.episode_count,
			season_count     = EXCLUDED.season_count,
			metadata         = EXCLUDED.metadata
		RETURNING id
	`,
		in.ExternalSource, in.ExternalID, string(in.Kind),
		in.Title, nullStr(in.TitleNative), nullStr(in.Synopsis),
		in.ReleaseYear, in.RuntimeMinutes,
		nullStr(in.PosterURL), nullStr(in.BackdropURL),
		in.AverageRating, in.PopularityScore,
		string(in.Status), nullStr(in.AgeRating),
		in.EpisodeCount, in.SeasonCount,
		meta,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("upsert title: %w", err)
	}

	if err := syncGenres(ctx, tx, id, in.Genres); err != nil {
		return "", err
	}
	if err := syncPeople(ctx, tx, id, in.People); err != nil {
		return "", err
	}
	if err := syncImages(ctx, tx, id, in.Images); err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit tx: %w", err)
	}
	return id.String(), nil
}

// Get fetches a single title with its denormalized genres.
func (r *Repo) Get(ctx context.Context, id uuid.UUID) (Title, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+titleColumns+`,
		       coalesce(
		         (SELECT array_agg(g.slug ORDER BY g.slug)
		          FROM catalog_title_genres tg
		          JOIN catalog_genres g ON g.id = tg.genre_id
		          WHERE tg.title_id = t.id), '{}'::text[]) AS genres
		FROM catalog_titles t
		WHERE t.id = $1
	`, id)

	t, err := scanTitle(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Title{}, ErrNotFound
		}
		return Title{}, err
	}
	return t, nil
}

// GetDetail joins people + images for the Detail page.
func (r *Repo) GetDetail(ctx context.Context, id uuid.UUID) (TitleDetail, error) {
	t, err := r.Get(ctx, id)
	if err != nil {
		return TitleDetail{}, err
	}

	peopleRows, err := r.pool.Query(ctx, `
		SELECT p.id, p.name, coalesce(p.photo_url, ''), tp.role::text,
		       coalesce(tp.character_name, ''), tp.ord
		FROM catalog_title_people tp
		JOIN catalog_people p ON p.id = tp.person_id
		WHERE tp.title_id = $1
		ORDER BY tp.role, tp.ord, p.name
	`, id)
	if err != nil {
		return TitleDetail{}, fmt.Errorf("select people: %w", err)
	}
	defer peopleRows.Close()

	var credits []TitleCredit
	for peopleRows.Next() {
		var c TitleCredit
		var personID uuid.UUID
		if err := peopleRows.Scan(&personID, &c.Name, &c.PhotoURL, &c.Role, &c.CharacterName, &c.Ord); err != nil {
			return TitleDetail{}, fmt.Errorf("scan person: %w", err)
		}
		c.PersonID = personID.String()
		credits = append(credits, c)
	}

	imgRows, err := r.pool.Query(ctx, `
		SELECT kind, url, coalesce(width,0), coalesce(height,0), priority
		FROM catalog_images
		WHERE title_id = $1
		ORDER BY kind, priority, url
	`, id)
	if err != nil {
		return TitleDetail{}, fmt.Errorf("select images: %w", err)
	}
	defer imgRows.Close()

	var images []Image
	for imgRows.Next() {
		var img Image
		if err := imgRows.Scan(&img.Kind, &img.URL, &img.Width, &img.Height, &img.Priority); err != nil {
			return TitleDetail{}, fmt.Errorf("scan image: %w", err)
		}
		images = append(images, img)
	}

	return TitleDetail{Title: t, People: credits, Images: images}, nil
}

// Featured returns the top-ranked titles for the Home hero. Ordered by
// popularity with an optional kind filter.
func (r *Repo) Featured(ctx context.Context, kind Kind, limit int) ([]Title, error) {
	if limit <= 0 {
		limit = 20
	}
	args := []any{limit}
	kindClause := ""
	if kind != "" {
		args = append(args, string(kind))
		kindClause = fmt.Sprintf("WHERE t.kind = $%d::catalog_kind", len(args))
	}
	rows, err := r.pool.Query(ctx, `
		SELECT `+titleColumns+`,
		       coalesce(
		         (SELECT array_agg(g.slug ORDER BY g.slug)
		          FROM catalog_title_genres tg
		          JOIN catalog_genres g ON g.id = tg.genre_id
		          WHERE tg.title_id = t.id), '{}'::text[]) AS genres
		FROM catalog_titles t
		`+kindClause+`
		ORDER BY t.popularity_score DESC NULLS LAST, t.average_rating DESC NULLS LAST
		LIMIT $1
	`, args...)
	if err != nil {
		return nil, fmt.Errorf("featured: %w", err)
	}
	defer rows.Close()
	return scanTitles(rows)
}

// ByIDs fetches a batch of titles ordered by the input slice. Used after
// a Meilisearch search — search returns ids, we hydrate.
func (r *Repo) ByIDs(ctx context.Context, ids []uuid.UUID) ([]Title, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT `+titleColumns+`,
		       coalesce(
		         (SELECT array_agg(g.slug ORDER BY g.slug)
		          FROM catalog_title_genres tg
		          JOIN catalog_genres g ON g.id = tg.genre_id
		          WHERE tg.title_id = t.id), '{}'::text[]) AS genres
		FROM catalog_titles t
		WHERE t.id = ANY($1)
	`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	unsorted, err := scanTitles(rows)
	if err != nil {
		return nil, err
	}
	// Preserve input order (Meilisearch relevance).
	idx := make(map[string]Title, len(unsorted))
	for _, t := range unsorted {
		idx[t.ID] = t
	}
	out := make([]Title, 0, len(ids))
	for _, id := range ids {
		if t, ok := idx[id.String()]; ok {
			out = append(out, t)
		}
	}
	return out, nil
}

// GenreWithCount is what the Home chips / Search facets consume:
// stable slug + display label + how many titles carry the genre. Sorted
// desc by count so the most useful filters surface first.
type GenreWithCount struct {
	Slug       string
	Label      string
	TitleCount int
}

// Genres returns every genre that has at least one title attached,
// ordered by title count desc. The limit guards against a runaway UI
// query; 200 is well above any realistic genre list.
func (r *Repo) Genres(ctx context.Context, limit int) ([]GenreWithCount, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := r.pool.Query(ctx, `
		SELECT g.slug, g.label, count(tg.title_id) AS n
		FROM catalog_genres g
		JOIN catalog_title_genres tg ON tg.genre_id = g.id
		GROUP BY g.id, g.slug, g.label
		HAVING count(tg.title_id) > 0
		ORDER BY n DESC, g.slug ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("genres: %w", err)
	}
	defer rows.Close()

	out := make([]GenreWithCount, 0, 32)
	for rows.Next() {
		var g GenreWithCount
		if err := rows.Scan(&g.Slug, &g.Label, &g.TitleCount); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// AllForIndexing streams every catalog row as a cursor-friendly slice for
// bulk reindexing. In practice we reindex incrementally per upsert, but
// after a Meilisearch reset this is how we rebuild from scratch.
func (r *Repo) AllForIndexing(ctx context.Context, batch int, offset int) ([]Title, error) {
	if batch <= 0 {
		batch = 500
	}
	rows, err := r.pool.Query(ctx, `
		SELECT `+titleColumns+`,
		       coalesce(
		         (SELECT array_agg(g.slug ORDER BY g.slug)
		          FROM catalog_title_genres tg
		          JOIN catalog_genres g ON g.id = tg.genre_id
		          WHERE tg.title_id = t.id), '{}'::text[]) AS genres
		FROM catalog_titles t
		ORDER BY t.id
		LIMIT $1 OFFSET $2
	`, batch, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTitles(rows)
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

const titleColumns = `
	t.id, t.external_source, t.external_id, t.kind::text, t.title,
	coalesce(t.title_native, ''), coalesce(t.synopsis, ''),
	t.release_year, t.runtime_minutes,
	coalesce(t.poster_url, ''), coalesce(t.backdrop_url, ''),
	t.average_rating, t.popularity_score,
	coalesce(t.status::text, ''), coalesce(t.age_rating, ''),
	t.episode_count, t.season_count,
	t.metadata, t.created_at, t.updated_at
`

type rowScanner interface{ Scan(dest ...any) error }

func scanTitle(row rowScanner) (Title, error) {
	var (
		t          Title
		id         uuid.UUID
		kindStr    string
		statusStr  string
		metaBytes  []byte
		genreSlugs []string
	)
	if err := row.Scan(
		&id, &t.ExternalSource, &t.ExternalID, &kindStr, &t.Title,
		&t.TitleNative, &t.Synopsis,
		&t.ReleaseYear, &t.RuntimeMinutes,
		&t.PosterURL, &t.BackdropURL,
		&t.AverageRating, &t.PopularityScore,
		&statusStr, &t.AgeRating,
		&t.EpisodeCount, &t.SeasonCount,
		&metaBytes, &t.CreatedAt, &t.UpdatedAt,
		&genreSlugs,
	); err != nil {
		return Title{}, err
	}
	t.ID = id.String()
	t.Kind = Kind(kindStr)
	t.Status = Status(statusStr)
	t.Genres = genreSlugs
	if len(metaBytes) > 0 {
		_ = json.Unmarshal(metaBytes, &t.Metadata)
	}
	return t, nil
}

func scanTitles(rows pgx.Rows) ([]Title, error) {
	out := make([]Title, 0, 16)
	for rows.Next() {
		t, err := scanTitle(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// syncGenres replaces the title's genre set with the supplied slugs. Each
// missing slug is upserted into catalog_genres first. Keeping the reconcile
// eager (DELETE + INSERT) is fine because a title rarely has more than a
// handful of genres.
func syncGenres(ctx context.Context, tx pgx.Tx, titleID uuid.UUID, slugs []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM catalog_title_genres WHERE title_id = $1`, titleID); err != nil {
		return fmt.Errorf("clear genres: %w", err)
	}
	for _, raw := range slugs {
		slug := strings.ToLower(strings.TrimSpace(raw))
		if slug == "" {
			continue
		}
		var genreID uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO catalog_genres (slug, label)
			VALUES ($1, $2)
			ON CONFLICT (slug) DO UPDATE SET slug = EXCLUDED.slug
			RETURNING id
		`, slug, humanizeSlug(slug)).Scan(&genreID)
		if err != nil {
			return fmt.Errorf("upsert genre %q: %w", slug, err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_title_genres (title_id, genre_id)
			VALUES ($1, $2) ON CONFLICT DO NOTHING
		`, titleID, genreID); err != nil {
			return fmt.Errorf("link genre: %w", err)
		}
	}
	return nil
}

func syncPeople(ctx context.Context, tx pgx.Tx, titleID uuid.UUID, people []UpsertPerson) error {
	if _, err := tx.Exec(ctx, `DELETE FROM catalog_title_people WHERE title_id = $1`, titleID); err != nil {
		return fmt.Errorf("clear people: %w", err)
	}

	// Sort by external id so concurrent sync runs acquire row locks in
	// the same order — eliminates the classic "A waits for B, B waits
	// for A" deadlock when two workflows touch a shared voice actor.
	sorted := make([]UpsertPerson, len(people))
	copy(sorted, people)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j-1].ExternalID > sorted[j].ExternalID; j-- {
			sorted[j-1], sorted[j] = sorted[j], sorted[j-1]
		}
	}

	for _, p := range sorted {
		if p.ExternalID == "" || p.Name == "" {
			continue
		}
		var personID uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO catalog_people (external_source, external_id, name, photo_url, metadata)
			VALUES ($1, $2, $3, $4, '{}'::jsonb)
			ON CONFLICT (external_source, external_id) DO UPDATE SET
				name = EXCLUDED.name,
				photo_url = EXCLUDED.photo_url
			RETURNING id
		`, p.ExternalSource, p.ExternalID, p.Name, nullStr(p.PhotoURL)).Scan(&personID)
		if err != nil {
			return fmt.Errorf("upsert person %s: %w", p.Name, err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_title_people (title_id, person_id, role, character_name, ord)
			VALUES ($1, $2, $3::catalog_person_role, $4, $5)
			ON CONFLICT (title_id, person_id, role, character_name) DO UPDATE SET ord = EXCLUDED.ord
		`, titleID, personID, string(p.Role), nullStr(p.CharacterName), p.Ord); err != nil {
			return fmt.Errorf("link person: %w", err)
		}
	}
	return nil
}

func syncImages(ctx context.Context, tx pgx.Tx, titleID uuid.UUID, images []Image) error {
	if _, err := tx.Exec(ctx, `DELETE FROM catalog_images WHERE title_id = $1`, titleID); err != nil {
		return fmt.Errorf("clear images: %w", err)
	}
	for _, img := range images {
		if img.URL == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_images (title_id, kind, url, width, height, priority)
			VALUES ($1, $2, $3, NULLIF($4,0), NULLIF($5,0), $6)
			ON CONFLICT DO NOTHING
		`, titleID, img.Kind, img.URL, img.Width, img.Height, img.Priority); err != nil {
			return fmt.Errorf("insert image: %w", err)
		}
	}
	return nil
}

// humanizeSlug converts "slice-of-life" → "Slice Of Life" for the label
// column. Cheap; good enough until we add real localization.
func humanizeSlug(slug string) string {
	parts := strings.Split(slug, "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
