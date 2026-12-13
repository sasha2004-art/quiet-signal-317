//go:build ignore

// Probe for the (undocumented) Yandex Games catalogue JSON API.
//
// It is a research tool, not production code: it is excluded from the module
// build with the "ignore" tag. Run it explicitly:
//
//	go run scripts/research/yandex_catalog_probe.go -tag 177 -out /tmp/yg-mp.json
//
// Only the Go standard library is used.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBase    = "https://yandex.ru/games/api"
	defaultReferer = "https://yandex.ru/games/"
	defaultUA      = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/160.0.0.0 Safari/537.36"
)

type config struct {
	base          string
	lang          string
	tagID         int
	gamesCount    int
	maxPages      int
	delay         time.Duration
	timeout       time.Duration
	out           string
	minVotes      int
	onlineOnly    bool
	coopOnly      bool
	pvpOnly       bool
	detailsTop    int
	limit         int
	format        string
	descLimit     int
	resolveTag    bool
	resolveCats   bool
	pretty        bool
	sortBy        string
	userAgent     string
	includeTagIDs bool
}

type feedResponse struct {
	Feed     json.RawMessage `json:"feed"`
	PageInfo struct {
		NextPageID  string `json:"nextPageId"`
		HasNextPage bool   `json:"hasNextPage"`
		IsFirstPage bool   `json:"isFirstPage"`
	} `json:"pageInfo"`
}

type tagsResponse struct {
	Tags []struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
		Slug  string `json:"slug"`
	} `json:"tags"`
}

type categoriesResponse struct {
	Categories []struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Title string `json:"title"`
	} `json:"categories"`
}

type rawGame struct {
	AppID       int     `json:"appID"`
	AppSlug     string  `json:"appSlug"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Rating      float64 `json:"rating"`
	RatingCount int     `json:"ratingCount"`
	CategoryIDs []int   `json:"categoryIDs"`
	TagIDs      []int   `json:"tagIDs"`
	Media       struct {
		Cover struct {
			PrefixURL string `json:"prefix-url"`
			MainColor string `json:"mainColor"`
		} `json:"cover"`
		Icon struct {
			PrefixURL string `json:"prefix-url"`
			MainColor string `json:"mainColor"`
		} `json:"icon"`
	} `json:"media"`
	CategoriesNames []string `json:"categoriesNames"`
}

type gameOut struct {
	ID          string   `json:"id"`
	AppID       int      `json:"appId"`
	Title       string   `json:"title"`
	Slug        string   `json:"slug,omitempty"`
	Description string   `json:"description,omitempty"`
	LaunchURL   string   `json:"launchUrl"`
	CoverURL    string   `json:"coverUrl,omitempty"`
	CoverColor  string   `json:"coverColor,omitempty"`
	Rating      float64  `json:"rating"`
	RatingCount int      `json:"ratingCount"`
	Tags        []int    `json:"tags,omitempty"`
	Categories  []int    `json:"categories,omitempty"`
	CategorySet []string `json:"categoryNames,omitempty"`
	Badges      []string `json:"badges"`
}

type output struct {
	Source    string         `json:"source"`
	FetchedAt string         `json:"fetchedAt"`
	TagID     int            `json:"tagId"`
	TagTitle  string         `json:"tagTitle,omitempty"`
	Count     int            `json:"count"`
	Games     []gameOut      `json:"games"`
	TagMap    map[string]int `json:"tagTitles,omitempty"`
}

func main() {
	cfg := parseFlags()
	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func parseFlags() config {
	var cfg config
	flag.StringVar(&cfg.base, "base", defaultBase, "API base URL")
	flag.StringVar(&cfg.lang, "lang", "ru", "catalogue language")
	flag.IntVar(&cfg.tagID, "tag", 177, "tag id to fetch (177 = мультиплеер)")
	flag.IntVar(&cfg.gamesCount, "games-count", 100, "games per page (the site uses 24, up to 100 works)")
	flag.IntVar(&cfg.maxPages, "max-pages", 10, "page limit, 0 = until hasNextPage is false")
	flag.DurationVar(&cfg.delay, "delay", 250*time.Millisecond, "pause between page requests")
	flag.DurationVar(&cfg.timeout, "timeout", 30*time.Second, "per-request timeout")
	flag.StringVar(&cfg.out, "out", "", "output JSON file (default stdout)")
	flag.IntVar(&cfg.minVotes, "min-votes", 0, "drop games with fewer ratingCount votes")
	flag.BoolVar(&cfg.onlineOnly, "online-only", false, "require tag 196 (онлайн)")
	flag.BoolVar(&cfg.coopOnly, "coop-only", false, "require tag 957 (кооперативные)")
	flag.BoolVar(&cfg.pvpOnly, "pvp-only", false, "require tag 748 (PVP)")
	flag.IntVar(&cfg.detailsTop, "details-top", 0, "fetch descriptions for the top N games via get_games")
	flag.IntVar(&cfg.limit, "limit", 0, "keep only the first N games after sorting, 0 = all")
	flag.StringVar(&cfg.format, "format", "probe", "output format: probe or catalog (internal/catalog/games.json)")
	flag.IntVar(&cfg.descLimit, "desc-limit", 220, "truncate descriptions to N runes in catalog format, 0 = keep all")
	flag.BoolVar(&cfg.resolveTag, "resolve-tag", true, "fetch tag titles")
	flag.BoolVar(&cfg.resolveCats, "resolve-categories", true, "fetch category titles")
	flag.BoolVar(&cfg.pretty, "pretty", true, "pretty-print JSON")
	flag.StringVar(&cfg.sortBy, "sort", "votes", "sort: votes, rating, title or feed")
	flag.StringVar(&cfg.userAgent, "ua", defaultUA, "User-Agent header")
	flag.BoolVar(&cfg.includeTagIDs, "tag-ids", true, "include raw tag ids in output")
	flag.Parse()
	return cfg
}

func run(cfg config) error {
	ctx := context.Background()
	client := &http.Client{}

	games, pages, err := fetchTagFeed(ctx, client, cfg)
	if err != nil {
		return err
	}
	if cfg.minVotes > 0 || cfg.onlineOnly || cfg.coopOnly || cfg.pvpOnly {
		games = filterGames(games, cfg)
	}

	if cfg.sortBy != "feed" && cfg.sortBy != "" {
		sortGames(games, cfg.sortBy)
	}
	if cfg.limit > 0 && len(games) > cfg.limit {
		games = games[:cfg.limit]
	}

	out := output{
		Source:    buildFeedURL(cfg, ""),
		FetchedAt: time.Now().Format(time.RFC3339),
		TagID:     cfg.tagID,
		Games:     make([]gameOut, 0, len(games)),
	}
	if cfg.resolveTag {
		tagTitle, tagMap, err := fetchTagTitles(ctx, client, cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "warn: tag titles:", err)
		} else {
			out.TagTitle = tagTitle[cfg.tagID]
			if cfg.includeTagIDs {
				out.TagMap = tagMap
			}
		}
	}
	cats := map[int]string{}
	if cfg.resolveCats {
		var err error
		cats, err = fetchCategoryTitles(ctx, client, cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "warn: category titles:", err)
		}
	}

	for _, g := range games {
		out.Games = append(out.Games, convertGame(g, cats, cfg.includeTagIDs))
	}
	out.Count = len(out.Games)

	if cfg.detailsTop > 0 && len(out.Games) > 0 {
		n := cfg.detailsTop
		if n > len(out.Games) {
			n = len(out.Games)
		}
		ids := make([]int, 0, n)
		for _, g := range out.Games[:n] {
			ids = append(ids, g.AppID)
		}
		details, err := fetchDetails(ctx, client, cfg, ids)
		if err != nil {
			fmt.Fprintln(os.Stderr, "warn: details:", err)
		} else {
			byID := make(map[int]rawGame, len(details))
			for _, d := range details {
				byID[d.AppID] = d
			}
			for i := range out.Games {
				d, ok := byID[out.Games[i].AppID]
				if !ok {
					continue
				}
				out.Games[i].Description = d.Description
				if len(out.Games[i].CategorySet) == 0 && len(d.CategoriesNames) > 0 {
					out.Games[i].CategorySet = d.CategoriesNames
				}
			}
		}
	}

	fmt.Fprintf(os.Stderr, "fetched %d unique games in %d pages (tag %d)\n", out.Count, pages, cfg.tagID)
	if cfg.format == "catalog" {
		return writeJSON(cfg, toCatalogGames(out.Games, cfg.descLimit))
	}
	return writeJSON(cfg, out)
}

type catalogGame struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Genres      []string `json:"genres"`
	CoverURL    string   `json:"coverUrl,omitempty"`
	LaunchURL   string   `json:"launchUrl"`
}

func toCatalogGames(games []gameOut, descLimit int) []catalogGame {
	out := make([]catalogGame, 0, len(games))
	for _, g := range games {
		genres := g.CategorySet
		if len(genres) == 0 {
			genres = []string{"Мультиплеер"}
		}
		if len(genres) > 3 {
			genres = genres[:3]
		}
		out = append(out, catalogGame{
			ID:          g.ID,
			Title:       g.Title,
			Description: truncateRunes(g.Description, descLimit),
			Genres:      genres,
			CoverURL:    g.CoverURL,
			LaunchURL:   g.LaunchURL,
		})
	}
	return out
}

func truncateRunes(s string, limit int) string {
	s = strings.TrimSpace(s)
	if limit <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit]) + "…"
}

func fetchTagFeed(ctx context.Context, client *http.Client, cfg config) ([]rawGame, int, error) {
	var all []rawGame
	seen := make(map[int]struct{})
	pageID := ""
	pages := 0
	for {
		if cfg.maxPages > 0 && pages >= cfg.maxPages {
			break
		}
		u := buildFeedURL(cfg, pageID)
		body, err := httpGet(ctx, client, cfg, u)
		if err != nil {
			return nil, pages, fmt.Errorf("page %d: %w", pages+1, err)
		}
		var resp feedResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, pages, fmt.Errorf("page %d: parse: %w", pages+1, err)
		}
		games, err := extractGames(resp.Feed)
		if err != nil {
			return nil, pages, fmt.Errorf("page %d: extract: %w", pages+1, err)
		}
		for _, g := range games {
			if g.AppID == 0 {
				continue
			}
			if _, ok := seen[g.AppID]; ok {
				continue
			}
			seen[g.AppID] = struct{}{}
			all = append(all, g)
		}
		pages++
		if !resp.PageInfo.HasNextPage || resp.PageInfo.NextPageID == "" || resp.PageInfo.NextPageID == pageID {
			break
		}
		pageID = resp.PageInfo.NextPageID
		time.Sleep(cfg.delay)
	}
	return all, pages, nil
}

func buildFeedURL(cfg config, pageID string) string {
	q := url.Values{}
	q.Set("lang", cfg.lang)
	q.Set("tag_id", strconv.Itoa(cfg.tagID))
	q.Set("games_count", strconv.Itoa(cfg.gamesCount))
	if pageID != "" {
		q.Set("page_id", pageID)
	}
	return strings.TrimRight(cfg.base, "/") + "/catalogue/v2/feed/?" + q.Encode()
}

func extractGames(raw json.RawMessage) ([]rawGame, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	var out []rawGame
	var walk func(any)
	walk = func(x any) {
		switch node := x.(type) {
		case map[string]any:
			typ, _ := node["type"].(string)
			if typ == "game" {
				if data, ok := node["data"].(map[string]any); ok {
					if g, ok := decodeGame(data); ok {
						out = append(out, g)
					}
				}
			}
			if typ == "found" {
				if items, ok := node["items"].([]any); ok {
					for _, item := range items {
						if data, ok := item.(map[string]any); ok {
							if g, ok := decodeGame(data); ok {
								out = append(out, g)
							}
						}
					}
				}
			}
			for _, child := range node {
				walk(child)
			}
		case []any:
			for _, child := range node {
				walk(child)
			}
		}
	}
	walk(v)
	return out, nil
}

func decodeGame(m map[string]any) (rawGame, bool) {
	b, err := json.Marshal(m)
	if err != nil {
		return rawGame{}, false
	}
	var g rawGame
	if err := json.Unmarshal(b, &g); err != nil || g.AppID == 0 {
		return rawGame{}, false
	}
	return g, true
}

func filterGames(games []rawGame, cfg config) []rawGame {
	out := games[:0]
	for _, g := range games {
		if g.RatingCount < cfg.minVotes {
			continue
		}
		if cfg.onlineOnly && !hasTag(g.TagIDs, 196) {
			continue
		}
		if cfg.coopOnly && !hasTag(g.TagIDs, 957) {
			continue
		}
		if cfg.pvpOnly && !hasTag(g.TagIDs, 748) {
			continue
		}
		out = append(out, g)
	}
	return out
}

func hasTag(tags []int, want int) bool {
	for _, t := range tags {
		if t == want {
			return true
		}
	}
	return false
}

func sortGames(games []rawGame, by string) {
	switch by {
	case "rating":
		sort.SliceStable(games, func(i, j int) bool { return games[i].Rating > games[j].Rating })
	case "title":
		sort.SliceStable(games, func(i, j int) bool { return strings.ToLower(games[i].Title) < strings.ToLower(games[j].Title) })
	default:
		sort.SliceStable(games, func(i, j int) bool { return games[i].RatingCount > games[j].RatingCount })
	}
}

func convertGame(g rawGame, cats map[int]string, includeTags bool) gameOut {
	out := gameOut{
		ID:          strconv.Itoa(g.AppID),
		AppID:       g.AppID,
		Title:       g.Title,
		Slug:        g.AppSlug,
		LaunchURL:   "https://yandex.ru/games/app/" + g.AppSlug,
		Rating:      g.Rating,
		RatingCount: g.RatingCount,
		Categories:  g.CategoryIDs,
		Badges:      badges(g.TagIDs),
	}
	if includeTags {
		out.Tags = g.TagIDs
	}
	if g.Media.Cover.PrefixURL != "" {
		out.CoverURL = strings.TrimRight(g.Media.Cover.PrefixURL, "/") + "/pjpg464x261"
		out.CoverColor = g.Media.Cover.MainColor
	}
	for _, id := range g.CategoryIDs {
		if title := cats[id]; title != "" {
			out.CategorySet = append(out.CategorySet, title)
		}
	}
	return out
}

func badges(tags []int) []string {
	var b []string
	if hasTag(tags, 177) {
		b = append(b, "multiplayer")
	}
	if hasTag(tags, 196) {
		b = append(b, "online")
	}
	if hasTag(tags, 957) {
		b = append(b, "coop")
	}
	if hasTag(tags, 748) {
		b = append(b, "pvp")
	}
	if hasTag(tags, 129) {
		b = append(b, "team")
	}
	if hasTag(tags, 98) {
		b = append(b, "company")
	}
	return b
}

func fetchTagTitles(ctx context.Context, client *http.Client, cfg config) (map[int]string, map[string]int, error) {
	u := strings.TrimRight(cfg.base, "/") + "/catalogue/v2/tags/?" + url.Values{"lang": {cfg.lang}}.Encode()
	body, err := httpGet(ctx, client, cfg, u)
	if err != nil {
		return nil, nil, err
	}
	var resp tagsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, nil, err
	}
	titles := make(map[int]string, len(resp.Tags))
	byTitle := make(map[string]int, len(resp.Tags))
	for _, t := range resp.Tags {
		titles[t.ID] = t.Title
		byTitle[t.Title] = t.ID
	}
	return titles, byTitle, nil
}

func fetchCategoryTitles(ctx context.Context, client *http.Client, cfg config) (map[int]string, error) {
	u := strings.TrimRight(cfg.base, "/") + "/catalogue/v2/feed/?" + url.Values{"lang": {cfg.lang}, "with_categories": {"1"}}.Encode()
	body, err := httpGet(ctx, client, cfg, u)
	if err != nil {
		return nil, err
	}
	var resp categoriesResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	out := make(map[int]string, len(resp.Categories))
	for _, c := range resp.Categories {
		out[c.ID] = c.Title
	}
	return out, nil
}

func fetchDetails(ctx context.Context, client *http.Client, cfg config, ids []int) ([]rawGame, error) {
	var out []rawGame
	for start := 0; start < len(ids); start += 40 {
		end := start + 40
		if end > len(ids) {
			end = len(ids)
		}
		payload, err := json.Marshal(map[string]any{"appIDs": ids[start:end], "format": "app"})
		if err != nil {
			return nil, err
		}
		u := strings.TrimRight(cfg.base, "/") + "/catalogue/v2/get_games?" + url.Values{"lang": {cfg.lang}}.Encode()
		body, err := httpPost(ctx, client, cfg, u, payload)
		if err != nil {
			return nil, err
		}
		var resp struct {
			Games []rawGame `json:"games"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, err
		}
		out = append(out, resp.Games...)
		time.Sleep(cfg.delay)
	}
	return out, nil
}

func httpGet(ctx context.Context, client *http.Client, cfg config, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	return doRequest(client, cfg, req)
}

func httpPost(ctx context.Context, client *http.Client, cfg config, u string, payload []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return doRequest(client, cfg, req)
}

func doRequest(client *http.Client, cfg config, req *http.Request) ([]byte, error) {
	req.Header.Set("User-Agent", cfg.userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", defaultReferer)
	req.Header.Set("Origin", "https://yandex.ru")
	ctx, cancel := context.WithTimeout(req.Context(), cfg.timeout)
	defer cancel()
	req = req.WithContext(ctx)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func writeJSON(cfg config, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if cfg.pretty {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		return err
	}
	if cfg.out == "" {
		_, err := os.Stdout.Write(buf.Bytes())
		return err
	}
	return os.WriteFile(cfg.out, buf.Bytes(), 0o644)
}
