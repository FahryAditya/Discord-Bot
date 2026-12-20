package anilist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

const defaultEndpoint = "https://graphql.anilist.co"

// ErrNotFound is returned when AniList has no matching result.
var ErrNotFound = errors.New("no matching result found on AniList")

// Client queries the AniList GraphQL API with bounded retries and TTL caching.
type Client struct {
	httpClient *http.Client
	endpoint   string
	cache      *ttlCache
}

// NewClient creates an AniList GraphQL client.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		endpoint:   defaultEndpoint,
		cache:      newTTLCache(256),
	}
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type graphQLResponse[T any] struct {
	Data   T `json:"data"`
	Errors []struct {
		Message string `json:"message"`
		Status  int    `json:"status"`
	} `json:"errors"`
}

func doGraphQL[T any](ctx context.Context, c *Client, query string, vars map[string]any) (T, error) {
	var zero T
	payload, err := json.Marshal(graphQLRequest{Query: query, Variables: vars})
	if err != nil {
		return zero, err
	}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return zero, ctx.Err()
			case <-time.After(400 * time.Millisecond):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
		if err != nil {
			return zero, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("anilist temporary HTTP %d", resp.StatusCode)
			continue
		}
		if resp.StatusCode == http.StatusNotFound {
			return zero, ErrNotFound
		}
		if resp.StatusCode != http.StatusOK {
			return zero, fmt.Errorf("anilist HTTP %d: %s", resp.StatusCode, string(body))
		}

		var parsed graphQLResponse[T]
		if err := json.Unmarshal(body, &parsed); err != nil {
			return zero, fmt.Errorf("decode anilist response: %w", err)
		}
		if len(parsed.Errors) > 0 {
			if parsed.Errors[0].Status == http.StatusNotFound {
				return zero, ErrNotFound
			}
			return zero, fmt.Errorf("anilist error: %s", parsed.Errors[0].Message)
		}

		return parsed.Data, nil
	}

	return zero, lastErr
}

// SearchMedia searches for an anime or manga by title.
func (c *Client) SearchMedia(ctx context.Context, mediaType, search string) (*Media, error) {
	key := fmt.Sprintf("media:%s:%s", mediaType, strings.ToLower(strings.TrimSpace(search)))
	if cached, ok := c.cache.Get(key); ok {
		return cached.(*Media), nil
	}

	const q = `
query ($search: String, $type: MediaType) {
  Media(search: $search, type: $type, sort: SEARCH_MATCH) {
    id
    title { romaji english native }
    type
    format
    status
    description(asHtml: false)
    episodes
    chapters
    volumes
    averageScore
    popularity
    season
    seasonYear
    genres
    siteUrl
    coverImage { large color }
    studios(isMain: true) {
      nodes { id name isAnimationStudio }
    }
  }
}`

	type data struct {
		Media *Media `json:"Media"`
	}
	res, err := doGraphQL[data](ctx, c, q, map[string]any{
		"search": search,
		"type":   mediaType,
	})
	if err != nil {
		return nil, err
	}
	if res.Media == nil {
		return nil, ErrNotFound
	}

	c.cache.Set(key, res.Media, 10*time.Minute)
	return res.Media, nil
}

// SearchCharacter searches for a character by name.
func (c *Client) SearchCharacter(ctx context.Context, search string) (*Character, error) {
	key := "char:" + strings.ToLower(strings.TrimSpace(search))
	if cached, ok := c.cache.Get(key); ok {
		return cached.(*Character), nil
	}

	const q = `
query ($search: String) {
  Character(search: $search, sort: SEARCH_MATCH) {
    id
    name { full native }
    description(asHtml: false)
    favourites
    siteUrl
    image { large }
    media(perPage: 4, sort: POPULARITY_DESC) {
      nodes {
        title { romaji english }
        type
      }
    }
  }
}`

	type data struct {
		Character *Character `json:"Character"`
	}
	res, err := doGraphQL[data](ctx, c, q, map[string]any{"search": search})
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	if res.Character != nil {
		c.cache.Set(key, res.Character, 10*time.Minute)
		return res.Character, nil
	}

	// Fallback for slight spelling typos (e.g. "mahiru shina" -> "Mahiru Shiina"):
	// search by the first/longest token and pick the closest Levenshtein match.
	tokens := strings.Fields(strings.TrimSpace(search))
	if len(tokens) > 1 {
		fallbackTerm := tokens[0]
		for _, t := range tokens[1:] {
			if len(t) > len(fallbackTerm) {
				fallbackTerm = t
			}
		}

		const pageQ = `
query ($search: String) {
  Page(page: 1, perPage: 10) {
    characters(search: $search, sort: FAVOURITES_DESC) {
      id
      name { full native }
      description(asHtml: false)
      favourites
      siteUrl
      image { large }
      media(perPage: 4, sort: POPULARITY_DESC) {
        nodes {
          title { romaji english }
          type
        }
      }
    }
  }
}`
		type pageData struct {
			Page struct {
				Characters []Character `json:"characters"`
			} `json:"Page"`
		}
		pageRes, pageErr := doGraphQL[pageData](ctx, c, pageQ, map[string]any{"search": fallbackTerm})
		if pageErr == nil && len(pageRes.Page.Characters) > 0 {
			best := pickClosestCharacter(search, pageRes.Page.Characters)
			c.cache.Set(key, best, 10*time.Minute)
			return best, nil
		}
	}

	return nil, ErrNotFound
}

func pickClosestCharacter(query string, candidates []Character) *Character {
	q := strings.ToLower(strings.TrimSpace(query))
	bestIdx := 0
	bestDist := levenshtein(q, strings.ToLower(candidates[0].Name.Full))
	for idx := 1; idx < len(candidates); idx++ {
		d := levenshtein(q, strings.ToLower(candidates[idx].Name.Full))
		if d < bestDist {
			bestDist = d
			bestIdx = idx
		}
	}
	chosen := candidates[bestIdx]
	return &chosen
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			m := cur[j-1] + 1
			if prev[j]+1 < m {
				m = prev[j] + 1
			}
			if prev[j-1]+cost < m {
				m = prev[j-1] + cost
			}
			cur[j] = m
		}
		prev = cur
	}
	return prev[len(rb)]
}

// SeasonalAnime returns top anime for the given season and year.
func (c *Client) SeasonalAnime(ctx context.Context, season string, year int, limit int) ([]Media, error) {
	if limit <= 0 || limit > 15 {
		limit = 10
	}
	season = strings.ToUpper(season)
	key := fmt.Sprintf("seasonal:%s:%d:%d", season, year, limit)
	if cached, ok := c.cache.Get(key); ok {
		return cached.([]Media), nil
	}

	const q = `
query ($season: MediaSeason, $year: Int, $perPage: Int) {
  Page(page: 1, perPage: $perPage) {
    media(season: $season, seasonYear: $year, type: ANIME, sort: POPULARITY_DESC, isAdult: false) {
      id
      title { romaji english native }
      format
      episodes
      averageScore
      genres
      siteUrl
    }
  }
}`

	type data struct {
		Page struct {
			Media []Media `json:"media"`
		} `json:"Page"`
	}
	res, err := doGraphQL[data](ctx, c, q, map[string]any{
		"season":  season,
		"year":    year,
		"perPage": limit,
	})
	if err != nil {
		return nil, err
	}

	c.cache.Set(key, res.Page.Media, 15*time.Minute)
	return res.Page.Media, nil
}

// UpcomingSchedule returns anime episodes airing within the next windowSeconds.
func (c *Client) UpcomingSchedule(ctx context.Context, windowSeconds int64, limit int) ([]AiringSchedule, error) {
	if limit <= 0 || limit > 15 {
		limit = 10
	}
	now := time.Now().Unix()
	key := fmt.Sprintf("schedule:%d:%d", now/300, limit)
	if cached, ok := c.cache.Get(key); ok {
		return cached.([]AiringSchedule), nil
	}

	const q = `
query ($start: Int, $end: Int, $perPage: Int) {
  Page(page: 1, perPage: $perPage) {
    airingSchedules(airingAt_greater: $start, airingAt_lesser: $end, sort: TIME) {
      id
      airingAt
      episode
      media {
        title { romaji english }
        siteUrl
        format
      }
    }
  }
}`

	type data struct {
		Page struct {
			AiringSchedules []AiringSchedule `json:"airingSchedules"`
		} `json:"Page"`
	}
	res, err := doGraphQL[data](ctx, c, q, map[string]any{
		"start":   now,
		"end":     now + windowSeconds,
		"perPage": limit,
	})
	if err != nil {
		return nil, err
	}

	c.cache.Set(key, res.Page.AiringSchedules, 5*time.Minute)
	return res.Page.AiringSchedules, nil
}

// RandomAnime picks a random popular anime, optionally filtered by genre.
func (c *Client) RandomAnime(ctx context.Context, genre string) (*Media, error) {
	page := rand.Intn(10) + 1

	const q = `
query ($page: Int, $genre: String) {
  Page(page: $page, perPage: 20) {
    media(type: ANIME, genre: $genre, sort: POPULARITY_DESC, isAdult: false) {
      id
      title { romaji english native }
      format
      status
      description(asHtml: false)
      episodes
      averageScore
      season
      seasonYear
      genres
      siteUrl
      coverImage { large color }
      studios(isMain: true) {
        nodes { id name isAnimationStudio }
      }
    }
  }
}`

	vars := map[string]any{"page": page}
	if strings.TrimSpace(genre) != "" {
		vars["genre"] = strings.TrimSpace(genre)
	}

	type data struct {
		Page struct {
			Media []Media `json:"media"`
		} `json:"Page"`
	}
	res, err := doGraphQL[data](ctx, c, q, vars)
	if err != nil {
		return nil, err
	}
	if len(res.Page.Media) == 0 {
		return nil, ErrNotFound
	}

	chosen := res.Page.Media[rand.Intn(len(res.Page.Media))]
	return &chosen, nil
}

// SearchStudio searches for an animation studio and its top anime.
func (c *Client) SearchStudio(ctx context.Context, search string) (*StudioDetail, error) {
	key := "studio:" + strings.ToLower(strings.TrimSpace(search))
	if cached, ok := c.cache.Get(key); ok {
		return cached.(*StudioDetail), nil
	}

	const q = `
query ($search: String) {
  Studio(search: $search, sort: SEARCH_MATCH) {
    id
    name
    isAnimationStudio
    favourites
    siteUrl
    media(perPage: 6, sort: POPULARITY_DESC) {
      nodes {
        title { romaji english }
        averageScore
        seasonYear
        siteUrl
      }
    }
  }
}`

	type data struct {
		Studio *StudioDetail `json:"Studio"`
	}
	res, err := doGraphQL[data](ctx, c, q, map[string]any{"search": search})
	if err != nil {
		return nil, err
	}
	if res.Studio == nil {
		return nil, ErrNotFound
	}

	c.cache.Set(key, res.Studio, 10*time.Minute)
	return res.Studio, nil
}

// CurrentSeason returns the current AniList season name and year.
func CurrentSeason(t time.Time) (string, int) {
	m := t.Month()
	switch {
	case m >= time.January && m <= time.March:
		return "WINTER", t.Year()
	case m >= time.April && m <= time.June:
		return "SPRING", t.Year()
	case m >= time.July && m <= time.September:
		return "SUMMER", t.Year()
	default:
		return "FALL", t.Year()
	}
}

// LatestAiredEpisode returns the most recently aired episode number for a media ID.
func (c *Client) LatestAiredEpisode(ctx context.Context, mediaID int) (int, string, string, error) {
	const q = `
query ($mediaId: Int, $now: Int) {
  Page(page: 1, perPage: 1) {
    airingSchedules(mediaId: $mediaId, airingAt_lesser: $now, sort: TIME_DESC) {
      episode
      media {
        siteUrl
        coverImage { large }
      }
    }
  }
}`

	type data struct {
		Page struct {
			AiringSchedules []struct {
				Episode int `json:"episode"`
				Media   struct {
					SiteURL    string     `json:"siteUrl"`
					CoverImage CoverImage `json:"coverImage"`
				} `json:"media"`
			} `json:"airingSchedules"`
		} `json:"Page"`
	}

	res, err := doGraphQL[data](ctx, c, q, map[string]any{
		"mediaId": mediaID,
		"now":     time.Now().Unix(),
	})
	if err != nil {
		return 0, "", "", err
	}
	if len(res.Page.AiringSchedules) == 0 {
		return 0, "", "", nil
	}
	item := res.Page.AiringSchedules[0]
	return item.Episode, item.Media.SiteURL, item.Media.CoverImage.Large, nil
}
