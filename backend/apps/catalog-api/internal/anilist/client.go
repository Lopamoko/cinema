// Package anilist is a minimal GraphQL client for the AniList media API.
//
// We care about one query: paginated popular anime with enough fields to
// populate a rich Detail page. AniList's GraphQL is permissive — no auth,
// 90 req/min anonymous — so the client stays small.
package anilist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Config holds the tunables. Defaults in catalog-api's Config cover dev.
type Config struct {
	Endpoint    string
	HTTPTimeout time.Duration
	PerPage     int
}

// Client is concurrency-safe (the underlying http.Client is).
type Client struct {
	http     *http.Client
	endpoint string
	perPage  int
}

func New(cfg Config) *Client {
	if cfg.Endpoint == "" {
		cfg.Endpoint = "https://graphql.anilist.co"
	}
	if cfg.HTTPTimeout <= 0 {
		cfg.HTTPTimeout = 30 * time.Second
	}
	if cfg.PerPage <= 0 || cfg.PerPage > 50 {
		cfg.PerPage = 50
	}
	return &Client{
		http:     &http.Client{Timeout: cfg.HTTPTimeout},
		endpoint: cfg.Endpoint,
		perPage:  cfg.PerPage,
	}
}

// Page is the paginated projection AniList returns from its Page() field.
type Page struct {
	Info  PageInfo
	Media []Media
}

type PageInfo struct {
	Total       int  `json:"total"`
	CurrentPage int  `json:"currentPage"`
	LastPage    int  `json:"lastPage"`
	HasNextPage bool `json:"hasNextPage"`
}

// Media captures the subset of AniList fields we promote into catalog rows.
// See https://anilist.github.io/ApiV2-GraphQL-Docs/ for the full shape.
type Media struct {
	ID            int               `json:"id"`
	IDMal         *int              `json:"idMal,omitempty"`
	Title         MediaTitle        `json:"title"`
	Description   string            `json:"description"`
	Type          string            `json:"type"`   // ANIME | MANGA
	Format        string            `json:"format"` // TV, MOVIE, OVA, ...
	Status        string            `json:"status"` // FINISHED, RELEASING, ...
	SeasonYear    *int              `json:"seasonYear,omitempty"`
	StartDate     FuzzyDate         `json:"startDate"`
	Episodes      *int              `json:"episodes,omitempty"`
	Duration      *int              `json:"duration,omitempty"`
	Genres        []string          `json:"genres"`
	AverageScore  *int              `json:"averageScore,omitempty"` // 0-100
	Popularity    *int              `json:"popularity,omitempty"`
	CoverImage    CoverImage        `json:"coverImage"`
	BannerImage   string            `json:"bannerImage"`
	Studios       StudioConnection  `json:"studios"`
	Characters    CharacterConn     `json:"characters"`
	Staff         StaffConnection   `json:"staff"`
	IsAdult       bool              `json:"isAdult"`
	Tags          []MediaTag        `json:"tags"`
}

type MediaTitle struct {
	Romaji  string `json:"romaji"`
	English string `json:"english"`
	Native  string `json:"native"`
}

type FuzzyDate struct {
	Year  *int `json:"year,omitempty"`
	Month *int `json:"month,omitempty"`
	Day   *int `json:"day,omitempty"`
}

type CoverImage struct {
	Large  string `json:"large"`
	Medium string `json:"medium"`
	Color  string `json:"color"`
}

type StudioConnection struct {
	Nodes []Studio `json:"nodes"`
}

type Studio struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CharacterConn struct {
	Edges []CharacterEdge `json:"edges"`
}

type CharacterEdge struct {
	Role         string          `json:"role"`
	Node         Person          `json:"node"`
	VoiceActors  []Person        `json:"voiceActors"`
}

type StaffConnection struct {
	Edges []StaffEdge `json:"edges"`
}

type StaffEdge struct {
	Role string `json:"role"`
	Node Person `json:"node"`
}

type Person struct {
	ID    int       `json:"id"`
	Name  PersonName `json:"name"`
	Image PersonImg `json:"image"`
}

type PersonName struct {
	Full string `json:"full"`
}

type PersonImg struct {
	Large string `json:"large"`
}

type MediaTag struct {
	Name string `json:"name"`
	Rank int    `json:"rank"`
}

// MediaSort controls the `sort` argument to the Page() query. AniList has
// more sort options; we expose the two useful to a seed-from-scratch sync.
type MediaSort string

const (
	SortPopularityDesc MediaSort = "POPULARITY_DESC"
	SortScoreDesc      MediaSort = "SCORE_DESC"
)

// FetchPopular returns one page of AniList anime sorted by popularity.
// Pages are 1-indexed.
func (c *Client) FetchPopular(ctx context.Context, pageNum int, sort MediaSort) (Page, error) {
	if pageNum < 1 {
		pageNum = 1
	}
	if sort == "" {
		sort = SortPopularityDesc
	}

	vars := map[string]any{
		"page":    pageNum,
		"perPage": c.perPage,
		"sort":    []string{string(sort)},
	}

	var resp struct {
		Data struct {
			Page struct {
				PageInfo PageInfo `json:"pageInfo"`
				Media    []Media  `json:"media"`
			} `json:"Page"`
		} `json:"data"`
		Errors []graphqlError `json:"errors"`
	}
	if err := c.do(ctx, popularQuery, vars, &resp); err != nil {
		return Page{}, err
	}
	if len(resp.Errors) > 0 {
		return Page{}, fmt.Errorf("anilist graphql: %s", resp.Errors[0].Message)
	}
	return Page{Info: resp.Data.Page.PageInfo, Media: resp.Data.Page.Media}, nil
}

type graphqlError struct {
	Message string `json:"message"`
}

func (c *Client) do(ctx context.Context, query string, vars map[string]any, out any) error {
	body, err := json.Marshal(map[string]any{"query": query, "variables": vars})
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("do: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := readSnippet(resp.Body)
		if resp.StatusCode == http.StatusTooManyRequests {
			return fmt.Errorf("anilist rate-limited (429): %s", snippet)
		}
		return fmt.Errorf("anilist status %d: %s", resp.StatusCode, snippet)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func readSnippet(r io.Reader) string {
	buf := make([]byte, 512)
	n, _ := io.ReadFull(r, buf)
	return strings.TrimSpace(string(buf[:n]))
}

// Validate the client construction with a sentinel error for tests that
// want to prove the "auth not required" property.
var ErrInvalidConfig = errors.New("anilist: invalid config")

// The GraphQL document. Kept as a constant so it ships with the binary
// and never drifts from what the tests pin against.
const popularQuery = `
query ($page: Int, $perPage: Int, $sort: [MediaSort]) {
  Page(page: $page, perPage: $perPage) {
    pageInfo {
      total
      currentPage
      lastPage
      hasNextPage
    }
    media(type: ANIME, sort: $sort, isAdult: false) {
      id
      idMal
      title { romaji english native }
      description(asHtml: false)
      type
      format
      status
      seasonYear
      startDate { year month day }
      episodes
      duration
      genres
      averageScore
      popularity
      coverImage { large medium color }
      bannerImage
      isAdult
      studios(isMain: true) { nodes { id name } }
      staff(sort: RELEVANCE, perPage: 8) {
        edges { role node { id name { full } image { large } } }
      }
      characters(sort: [ROLE, RELEVANCE], perPage: 8) {
        edges {
          role
          node { id name { full } image { large } }
          voiceActors(language: JAPANESE) { id name { full } image { large } }
        }
      }
      tags { name rank }
    }
  }
}
`
