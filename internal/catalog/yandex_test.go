package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const yandexFeedPage1 = `{
  "feed": [
    {
      "type": "grid_layout",
      "widgets": [
        {
          "type": "game",
          "data": {
            "appID": 1,
            "appSlug": "one",
            "title": "One",
            "rating": 4.5,
            "ratingCount": 100,
            "categoryIDs": [5],
            "tagIDs": [177, 196],
            "media": {"cover": {"prefix-url": "https://cdn.example/one/"}}
          }
        },
        {
          "type": "game",
          "data": {
            "appID": 2,
            "appSlug": "two",
            "title": "Two",
            "rating": 4.0,
            "ratingCount": 200,
            "categoryIDs": [16],
            "tagIDs": [177],
            "media": {"cover": {"prefix-url": "https://cdn.example/two/"}}
          }
        }
      ]
    }
  ],
  "pageInfo": {"nextPageId": "page-2", "hasNextPage": true}
}`

const yandexFeedPage2 = `{
  "feed": [
    {
      "type": "grid_layout",
      "widgets": [
        {
          "type": "game",
          "data": {
            "appID": 3,
            "appSlug": "three",
            "title": "Three",
            "rating": 4.2,
            "ratingCount": 150,
            "categoryIDs": [5],
            "tagIDs": [177, 196],
            "media": {"cover": {"prefix-url": "https://cdn.example/three/"}}
          }
        },
        {
          "type": "game",
          "data": {
            "appID": 2,
            "appSlug": "two",
            "title": "Two",
            "rating": 4.0,
            "ratingCount": 200,
            "categoryIDs": [16],
            "tagIDs": [177],
            "media": {"cover": {"prefix-url": "https://cdn.example/two/"}}
          }
        }
      ]
    }
  ],
  "pageInfo": {"hasNextPage": false}
}`

func newYandexTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/catalogue/v2/feed/":
			if got := r.URL.Query().Get("tag_id"); got != "177" {
				t.Errorf("tag_id = %q, want 177", got)
			}
			if r.URL.Query().Get("page_id") == "" {
				writeTestJSON(t, w, json.RawMessage(yandexFeedPage1))
				return
			}
			writeTestJSON(t, w, json.RawMessage(yandexFeedPage2))
		case "/catalogue/v2/get_games":
			var req struct {
				AppIDs []int `json:"appIDs"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("decode details request: %v", err)
			}
			games := make([]map[string]any, 0, len(req.AppIDs))
			for _, id := range req.AppIDs {
				category := "casual"
				if id == 2 {
					category = "simulator"
				}
				games = append(games, map[string]any{
					"appID":           id,
					"description":     fmt.Sprintf("desc-%d", id),
					"categoriesNames": []string{category},
				})
			}
			writeTestJSON(t, w, map[string]any{"games": games})
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
}

func writeTestJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("encode response: %v", err)
	}
}

func TestYandexSourceGames(t *testing.T) {
	t.Parallel()

	srv := newYandexTestServer(t)
	defer srv.Close()

	source := NewYandexSource(YandexConfig{
		BaseURL:  srv.URL,
		MaxGames: 3,
		Delay:    time.Millisecond,
		Timeout:  time.Second,
	})
	games, err := source.Games(context.Background())
	if err != nil {
		t.Fatalf("Games: %v", err)
	}
	if len(games) != 3 {
		t.Fatalf("games = %d, want 3", len(games))
	}

	wantOrder := []string{"2", "3", "1"} // ratingCount: 200, 150, 100
	for i, want := range wantOrder {
		if games[i].ID != want {
			t.Fatalf("games[%d].ID = %q, want %q", i, games[i].ID, want)
		}
	}

	two := games[0]
	if two.Title != "Two" || two.Description != "desc-2" {
		t.Fatalf("unexpected game: %+v", two)
	}
	if two.LaunchURL != "https://yandex.ru/games/app/two" {
		t.Fatalf("launchUrl = %q", two.LaunchURL)
	}
	if two.CoverURL != "https://cdn.example/two/pjpg464x261" {
		t.Fatalf("coverUrl = %q", two.CoverURL)
	}
	if len(two.Genres) != 1 || two.Genres[0] != "Симуляторы" {
		t.Fatalf("genres = %#v", two.Genres)
	}

	one := games[2]
	if len(one.Genres) != 1 || one.Genres[0] != "Казуальные" {
		t.Fatalf("genres = %#v", one.Genres)
	}
}

func TestYandexSourceOnlyOnline(t *testing.T) {
	t.Parallel()

	srv := newYandexTestServer(t)
	defer srv.Close()

	source := NewYandexSource(YandexConfig{
		BaseURL:    srv.URL,
		MaxGames:   5,
		OnlyOnline: true,
		Delay:      time.Millisecond,
		Timeout:    time.Second,
	})
	games, err := source.Games(context.Background())
	if err != nil {
		t.Fatalf("Games: %v", err)
	}
	if len(games) != 2 {
		t.Fatalf("games = %d, want 2 (only tag 196)", len(games))
	}
	if games[0].ID != "3" || games[1].ID != "1" {
		t.Fatalf("ids = %q, %q; want 3, 1", games[0].ID, games[1].ID)
	}
}

func TestYandexSourceMultipleSessionTags(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/catalogue/v2/get_games" {
			writeTestJSON(t, w, map[string]any{"games": []any{}})
			return
		}
		if r.URL.Path != "/catalogue/v2/feed/" {
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("page_id") != "" {
			t.Errorf("page_id must be empty on first page")
		}
		var feed string
		switch r.URL.Query().Get("tag_id") {
		case "177":
			feed = `{"feed":[{"type":"game","data":{"appID":1,"appSlug":"one","title":"Multi","ratingCount":100,"tagIDs":[177,196]}},
			                   {"type":"game","data":{"appID":2,"appSlug":"promo","title":"Promo no tag","ratingCount":500,"tagIDs":[196]}}]}`
		case "957":
			feed = `{"feed":[{"type":"game","data":{"appID":3,"appSlug":"coop","title":"Coop","ratingCount":300,"tagIDs":[957,177]}},
			                   {"type":"game","data":{"appID":4,"appSlug":"not-coop","title":"Not coop","ratingCount":400,"tagIDs":[177]}},
			                   {"type":"game","data":{"appID":1,"appSlug":"one","title":"Multi","ratingCount":100,"tagIDs":[177,196]}}]}`
		case "98":
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		default:
			t.Errorf("unexpected tag_id %q", r.URL.Query().Get("tag_id"))
			http.NotFound(w, r)
			return
		}
		writeTestJSON(t, w, json.RawMessage(feed))
	}))
	defer srv.Close()

	source := NewYandexSource(YandexConfig{
		BaseURL:  srv.URL,
		TagIDs:   []int{177, 957, 98},
		MaxGames: 5,
		Delay:    time.Millisecond,
		Timeout:  time.Second,
	})
	games, err := source.Games(context.Background())
	if err != nil {
		t.Fatalf("Games: %v", err)
	}
	// Один тег упал — остальные работают. Промо без нужного тега отфильтровано.
	if len(games) != 2 {
		t.Fatalf("games = %d, want 2: %+v", len(games), games)
	}
	if games[0].ID != "3" || games[1].ID != "1" {
		t.Fatalf("order = %s, %s; want 3, 1", games[0].ID, games[1].ID)
	}
}

func TestYandexSourceMinRatingCount(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeTestJSON(t, w, json.RawMessage(`{"feed":[
			{"type":"game","data":{"appID":1,"appSlug":"popular","title":"Popular","ratingCount":500,"tagIDs":[177]}},
			{"type":"game","data":{"appID":2,"appSlug":"empty","title":"No ratings","ratingCount":0,"tagIDs":[177]}}
		]}`))
	}))
	defer srv.Close()

	source := NewYandexSource(YandexConfig{
		BaseURL:        srv.URL,
		TagIDs:         []int{177},
		MaxGames:       5,
		MinRatingCount: 100,
		Delay:          time.Millisecond,
		Timeout:        time.Second,
	})
	games, err := source.Games(context.Background())
	if err != nil {
		t.Fatalf("Games: %v", err)
	}
	if len(games) != 1 || games[0].ID != "1" {
		t.Fatalf("games = %+v, want only popular", games)
	}
}

type fakeSource struct {
	name  string
	games []Game
	err   error
}

func (f fakeSource) Name() string { return f.name }

func (f fakeSource) Games(context.Context) ([]Game, error) {
	return f.games, f.err
}

func TestCatalogRefreshKeepsSnapshotOnError(t *testing.T) {
	t.Parallel()

	cat, err := New()
	if err != nil {
		t.Fatal(err)
	}
	before := cat.Games()
	cat.EnableSource(fakeSource{name: "fake", err: errors.New("network down")})

	if err := cat.Refresh(context.Background()); err == nil {
		t.Fatal("Refresh: want error")
	}
	after := cat.Games()
	if len(after) != len(before) {
		t.Fatalf("games changed: %d -> %d", len(before), len(after))
	}
	if _, ok := cat.Get(before[0].ID); !ok {
		t.Fatalf("Get(%q) not found after failed refresh", before[0].ID)
	}
	_, source, _, lastErr := cat.Stats()
	if source != "fake" || lastErr == nil {
		t.Fatalf("stats: source=%q lastErr=%v", source, lastErr)
	}
}

func TestCatalogRefreshSwapsGames(t *testing.T) {
	t.Parallel()

	cat, err := New()
	if err != nil {
		t.Fatal(err)
	}
	before := cat.Games()
	oldID := before[0].ID
	fresh := []Game{{ID: "fresh-1", Title: "Fresh", LaunchURL: "https://example.com/fresh"}}
	cat.EnableSource(fakeSource{name: "fake", games: fresh})
	if err := cat.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	games := cat.Games()
	if len(games) != len(before)+1 {
		t.Fatalf("games = %d, want %d (live + seed)", len(games), len(before)+1)
	}
	if games[0].ID != "fresh-1" {
		t.Fatalf("first game = %q, want fresh-1", games[0].ID)
	}
	if _, ok := cat.Get("fresh-1"); !ok {
		t.Fatal("Get(fresh-1) not found")
	}
	// Старые ID остаются известными и в витрине (seed), чтобы демо и активные
	// комнаты не зависели от текущего состава live-ленты.
	if _, ok := cat.Get(oldID); !ok {
		t.Fatalf("old game %q should stay known for launch", oldID)
	}
}

func TestAddFromYandexURLRejectsForeignHost(t *testing.T) {
	t.Parallel()

	cat, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		"https://evil.example/games/app/123",
		"http://127.0.0.1:8080/admin",
		"javascript:alert(1)",
	} {
		if _, err := cat.AddFromYandexURL(raw, "Hack"); err == nil {
			t.Fatalf("AddFromYandexURL(%q) = nil error, want rejection", raw)
		}
	}
}

func TestTruncateDescription(t *testing.T) {
	t.Parallel()

	got := truncateDescription("Первое предложение. Второе предложение, которое не влезает.", 20)
	if got != "Первое предложение…" {
		t.Fatalf("got %q", got)
	}
}
