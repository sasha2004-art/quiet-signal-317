package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultYandexBaseURL  = "https://yandex.ru/games/api"
	defaultYandexReferer  = "https://yandex.ru/games/"
	defaultYandexUA       = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/160.0.0.0 Safari/537.36"
	yandexMultiplayerTag  = 177
	yandexOnlineTag       = 196
	defaultYandexPageSize = 100
	defaultYandexMaxPages = 10
	defaultYandexMaxGames = 5
)

// YandexConfig настраивает источник каталога Яндекс Игр.
type YandexConfig struct {
	BaseURL   string
	UserAgent string
	// TagID — один тег; TagIDs — несколько (мультиплеер, кооперативные, для компании).
	// Если задан TagIDs, TagID игнорируется.
	TagID    int
	TagIDs   []int
	Lang     string
	MaxGames int
	PageSize int
	MaxPages int
	Delay    time.Duration
	Timeout  time.Duration
	// OnlyOnline требует тег «онлайн» (196) дополнительно к сессионному.
	OnlyOnline bool
	// MinRatingCount отсекает игры без оценок и случайный мусор.
	MinRatingCount int
}

// YandexSource читает ленту тега «мультиплеер» из внутреннего JSON API
// каталога Яндекс Игр. API недокументирован, поэтому вызывающий код обязан
// иметь встроенный fallback (Catalog.New + games.json).
type YandexSource struct {
	cfg    YandexConfig
	tags   []int
	client *http.Client
}

func NewYandexSource(cfg YandexConfig) *YandexSource {
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultYandexBaseURL
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = defaultYandexUA
	}
	if cfg.Lang == "" {
		cfg.Lang = "ru"
	}
	if cfg.MaxGames <= 0 {
		cfg.MaxGames = defaultYandexMaxGames
	}
	if cfg.PageSize <= 0 {
		cfg.PageSize = defaultYandexPageSize
	}
	if cfg.MaxPages <= 0 {
		cfg.MaxPages = defaultYandexMaxPages
	}
	if cfg.Delay < 0 {
		cfg.Delay = 0
	}
	if cfg.Delay == 0 {
		cfg.Delay = 250 * time.Millisecond
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	return &YandexSource{
		cfg:    cfg,
		tags:   normalizeTags(cfg.TagIDs, cfg.TagID),
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func normalizeTags(tags []int, fallback int) []int {
	seen := make(map[int]struct{}, len(tags)+1)
	out := make([]int, 0, len(tags)+1)
	for _, tag := range tags {
		if tag <= 0 {
			continue
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		out = append(out, tag)
	}
	if len(out) == 0 {
		if fallback <= 0 {
			fallback = yandexMultiplayerTag
		}
		out = append(out, fallback)
	}
	return out
}

func (s *YandexSource) Name() string { return "yandex" }

// Games собирает уникальные игры сессионных тегов, оставляет MaxGames самых
// популярных по ratingCount и подтягивает описания/категории одним batch-запросом.
func (s *YandexSource) Games(ctx context.Context) ([]Game, error) {
	raw, err := s.fetchFeed(ctx)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("yandex catalog: no games for tags %v", s.tags)
	}

	sort.SliceStable(raw, func(i, j int) bool {
		if raw[i].RatingCount == raw[j].RatingCount {
			return raw[i].Rating > raw[j].Rating
		}
		return raw[i].RatingCount > raw[j].RatingCount
	})
	if s.cfg.MinRatingCount > 0 {
		filtered := raw[:0]
		for _, game := range raw {
			if game.RatingCount >= s.cfg.MinRatingCount {
				filtered = append(filtered, game)
			}
		}
		raw = filtered
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("yandex catalog: no games pass filters")
	}
	if len(raw) > s.cfg.MaxGames {
		raw = raw[:s.cfg.MaxGames]
	}

	ids := make([]int, 0, len(raw))
	for _, game := range raw {
		ids = append(ids, game.AppID)
	}
	details, detailErr := s.fetchDetails(ctx, ids)
	if detailErr != nil {
		// Лента важнее описаний: продолжаем с пустыми description.
		details = map[int]yandexDetail{}
	}

	games := make([]Game, 0, len(raw))
	for _, item := range raw {
		game, ok := toGame(item, details[item.AppID])
		if ok {
			games = append(games, game)
		}
	}
	if len(games) == 0 {
		return nil, fmt.Errorf("yandex catalog: no valid games")
	}
	return games, nil
}

type yandexFeedResponse struct {
	Feed     json.RawMessage `json:"feed"`
	PageInfo struct {
		NextPageID  string `json:"nextPageId"`
		HasNextPage bool   `json:"hasNextPage"`
	} `json:"pageInfo"`
}

type yandexGame struct {
	AppID       int     `json:"appID"`
	AppSlug     string  `json:"appSlug"`
	Title       string  `json:"title"`
	Rating      float64 `json:"rating"`
	RatingCount int     `json:"ratingCount"`
	TagIDs      []int   `json:"tagIDs"`
	Media       struct {
		Cover struct {
			PrefixURL string `json:"prefix-url"`
		} `json:"cover"`
	} `json:"media"`
}

type yandexDetail struct {
	AppID           int      `json:"appID"`
	Description     string   `json:"description"`
	CategoriesNames []string `json:"categoriesNames"`
}

// fetchFeed обходит все сессионные теги. Падение одного тега не ломает
// остальные: fallback-снимок подставится только если не ответил ни один.
func (s *YandexSource) fetchFeed(ctx context.Context) ([]yandexGame, error) {
	var all []yandexGame
	seen := make(map[int]struct{})
	var firstErr error
	okTags := 0

	for _, tag := range s.tags {
		games, err := s.fetchTag(ctx, tag)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		okTags++
		for _, game := range games {
			if _, exists := seen[game.AppID]; exists {
				continue
			}
			seen[game.AppID] = struct{}{}
			all = append(all, game)
		}
	}
	if okTags == 0 {
		if firstErr == nil {
			firstErr = fmt.Errorf("yandex catalog: no tags configured")
		}
		return nil, firstErr
	}
	return all, nil
}

// fetchTag читает страницы одного тега. Оставляет только игры, у которых
// этот тег есть в tagIDs: лента может подмешивать промо из других подборок.
func (s *YandexSource) fetchTag(ctx context.Context, tag int) ([]yandexGame, error) {
	var out []yandexGame
	seen := make(map[int]struct{})
	pageID := ""

	for page := 0; page < s.cfg.MaxPages; page++ {
		if page > 0 {
			if err := sleepCtx(ctx, s.cfg.Delay); err != nil {
				return nil, err
			}
		}
		body, err := s.get(ctx, s.feedURL(tag, pageID))
		if err != nil {
			return nil, err
		}
		var resp yandexFeedResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("yandex feed: parse: %w", err)
		}
		games, err := extractFeedGames(resp.Feed)
		if err != nil {
			return nil, fmt.Errorf("yandex feed: extract: %w", err)
		}
		for _, game := range games {
			if game.AppID == 0 || !hasInt(game.TagIDs, tag) {
				continue
			}
			if s.cfg.OnlyOnline && !hasInt(game.TagIDs, yandexOnlineTag) {
				continue
			}
			if _, ok := seen[game.AppID]; ok {
				continue
			}
			seen[game.AppID] = struct{}{}
			out = append(out, game)
		}
		if !resp.PageInfo.HasNextPage || resp.PageInfo.NextPageID == "" || resp.PageInfo.NextPageID == pageID {
			break
		}
		pageID = resp.PageInfo.NextPageID
	}
	return out, nil
}

func (s *YandexSource) feedURL(tag int, pageID string) string {
	q := url.Values{}
	q.Set("lang", s.cfg.Lang)
	q.Set("tag_id", strconv.Itoa(tag))
	q.Set("games_count", strconv.Itoa(s.cfg.PageSize))
	if pageID != "" {
		q.Set("page_id", pageID)
	}
	return strings.TrimRight(s.cfg.BaseURL, "/") + "/catalogue/v2/feed/?" + q.Encode()
}

func extractFeedGames(raw json.RawMessage) ([]yandexGame, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	var out []yandexGame
	var walk func(any)
	walk = func(node any) {
		switch typed := node.(type) {
		case map[string]any:
			if typ, _ := typed["type"].(string); typ == "game" {
				if data, ok := typed["data"].(map[string]any); ok {
					if game, ok := decodeYandexGame(data); ok {
						out = append(out, game)
					}
				}
			}
			for _, child := range typed {
				walk(child)
			}
		case []any:
			for _, child := range typed {
				walk(child)
			}
		}
	}
	walk(value)
	return out, nil
}

func decodeYandexGame(data map[string]any) (yandexGame, bool) {
	raw, err := json.Marshal(data)
	if err != nil {
		return yandexGame{}, false
	}
	var game yandexGame
	if err := json.Unmarshal(raw, &game); err != nil || game.AppID == 0 {
		return yandexGame{}, false
	}
	return game, true
}

func (s *YandexSource) fetchDetails(ctx context.Context, ids []int) (map[int]yandexDetail, error) {
	out := make(map[int]yandexDetail, len(ids))
	for start := 0; start < len(ids); start += 40 {
		end := start + 40
		if end > len(ids) {
			end = len(ids)
		}
		if start > 0 {
			if err := sleepCtx(ctx, s.cfg.Delay); err != nil {
				return out, err
			}
		}
		payload, err := json.Marshal(map[string]any{
			"appIDs": ids[start:end],
			"format": "app",
		})
		if err != nil {
			return out, err
		}
		q := url.Values{"lang": {s.cfg.Lang}}
		body, err := s.post(ctx, strings.TrimRight(s.cfg.BaseURL, "/")+"/catalogue/v2/get_games?"+q.Encode(), payload)
		if err != nil {
			return out, err
		}
		var resp struct {
			Games []yandexDetail `json:"games"`
		}
		if err := json.Unmarshal(body, &resp); err != nil {
			return out, fmt.Errorf("yandex details: parse: %w", err)
		}
		for _, detail := range resp.Games {
			out[detail.AppID] = detail
		}
	}
	return out, nil
}

func (s *YandexSource) get(ctx context.Context, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	return s.do(req)
}

func (s *YandexSource) post(ctx context.Context, endpoint string, payload []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(payload)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return s.do(req)
}

func (s *YandexSource) do(req *http.Request) ([]byte, error) {
	req.Header.Set("User-Agent", s.cfg.UserAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", defaultYandexReferer)
	req.Header.Set("Origin", "https://yandex.ru")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("yandex request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("yandex response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("yandex HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func toGame(item yandexGame, detail yandexDetail) (Game, bool) {
	if item.Title == "" {
		return Game{}, false
	}
	slug := item.AppSlug
	if slug == "" {
		slug = strconv.Itoa(item.AppID)
	}

	genres := make([]string, 0, 3)
	for _, name := range detail.CategoriesNames {
		if title := categoryTitle(name); title != "" {
			genres = append(genres, title)
		}
	}
	if len(genres) == 0 {
		genres = []string{"Мультиплеер"}
	}
	if len(genres) > 3 {
		genres = genres[:3]
	}

	description := strings.TrimSpace(detail.Description)
	if description == "" {
		description = "Мультиплеерная игра из каталога Яндекс Игр"
	}
	description = truncateDescription(description, 200)

	cover := strings.TrimRight(item.Media.Cover.PrefixURL, "/")
	if cover != "" {
		cover += "/pjpg464x261"
	}

	return Game{
		ID:          strconv.Itoa(item.AppID),
		Title:       item.Title,
		Description: description,
		Genres:      genres,
		CoverURL:    cover,
		LaunchURL:   "https://yandex.ru/games/app/" + slug,
	}, true
}

func truncateDescription(s string, limit int) string {
	s = strings.TrimSpace(s)
	if limit <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	cut := runes[:limit]
	for i := len(cut) - 1; i > 0; i-- {
		if cut[i] == ' ' || cut[i] == '\n' || cut[i] == '\t' {
			cut = cut[:i]
			break
		}
	}
	return strings.TrimRight(string(cut), " ,.;:—-") + "…"
}

func categoryTitle(slug string) string {
	if title := categoryTitles[slug]; title != "" {
		return title
	}
	return slug
}

var categoryTitles = map[string]string{
	"for_two_persons": "Для двоих",
	"games_io":        "Игры .io",
	"casual":          "Казуальные",
	"arcade":          "Аркады",
	"action":          "Боевики",
	"puzzles":         "Головоломки",
	"tabletop":        "Настольные",
	"race":            "Гоночные игры",
	"simulator":       "Симуляторы",
	"strategy":        "Стратегии",
	"for_boys":        "Для мальчиков",
	"for_girls":       "Для девочек",
	"midcore":         "Мидкорные",
	"role":            "Ролевые",
	"horrors":         "Хорроры",
	"cards":           "Карточные",
	"sports":          "Спорт",
	"adventure":       "Приключения",
	"economic":        "Экономические",
	"kids":            "Детские",
	"quiz":            "Викторины",
	"match3":          "Три в ряд",
	"balloons":        "Шарики",
	"educational":     "Обучающие",
	"novels":          "Новеллы",
	"casino":          "Казино",
	"for_babies":      "Для малышей",
	"new":             "Новые",
	"editors_choice":  "Популярные",
}

func hasInt(values []int, want int) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func sleepCtx(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
