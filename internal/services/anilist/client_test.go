package anilist

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCurrentSeason(t *testing.T) {
	cases := []struct {
		month  time.Month
		season string
	}{
		{time.February, "WINTER"},
		{time.May, "SPRING"},
		{time.August, "SUMMER"},
		{time.November, "FALL"},
	}

	for _, tc := range cases {
		s, y := CurrentSeason(time.Date(2026, tc.month, 15, 0, 0, 0, 0, time.UTC))
		if s != tc.season || y != 2026 {
			t.Fatalf("month %v: expected (%s, 2026), got (%s, %d)", tc.month, tc.season, s, y)
		}
	}
}

func TestSearchMedia_AndCache(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"Media": map[string]any{
					"id":           154587,
					"type":         "ANIME",
					"format":       "TV",
					"status":       "FINISHED",
					"episodes":     28,
					"averageScore": 91,
					"title": map[string]any{
						"romaji":  "Sousou no Frieren",
						"english": "Frieren: Beyond Journey's End",
					},
				},
			},
		})
	}))
	defer srv.Close()

	client := NewClient()
	client.endpoint = srv.URL

	ctx := context.Background()
	m1, err := client.SearchMedia(ctx, "ANIME", "Frieren")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m1.Title.DisplayTitle() != "Frieren: Beyond Journey's End" || m1.Episodes != 28 {
		t.Fatalf("unexpected media: %+v", m1)
	}

	// Second call with same query should hit TTL cache without hitting server.
	m2, err := client.SearchMedia(ctx, "ANIME", "frieren")
	if err != nil {
		t.Fatalf("unexpected cached error: %v", err)
	}
	if m2.ID != m1.ID || calls != 1 {
		t.Fatalf("expected 1 HTTP call (cached), got %d", calls)
	}
}

func TestSearchCharacter_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":[{"message":"Not Found.","status":404}],"data":{"Character":null}}`))
	}))
	defer srv.Close()

	client := NewClient()
	client.endpoint = srv.URL

	_, err := client.SearchCharacter(context.Background(), "nonexistent-character-xyz")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestSearchCharacter_TypoFallback(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"message":"Not Found.","status":404}],"data":{"Character":null}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"Page": map[string]any{
					"characters": []map[string]any{
						{"id": 126667, "name": map[string]any{"full": "Mahiru Tsuyuzaki"}},
						{"id": 195602, "name": map[string]any{"full": "Mahiru Shiina"}},
					},
				},
			},
		})
	}))
	defer srv.Close()

	client := NewClient()
	client.endpoint = srv.URL

	ch, err := client.SearchCharacter(context.Background(), "mahiru shina")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ch.Name.Full != "Mahiru Shiina" {
		t.Fatalf("expected Mahiru Shiina, got %q", ch.Name.Full)
	}
}
