package catalog

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed games.json
var gamesJSON embed.FS

// Game — карточка игры, контракт с web/src/api/types.ts.
type Game struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Genres      []string `json:"genres"`
	CoverURL    string   `json:"coverUrl,omitempty"`
	LaunchURL   string   `json:"launchUrl"`
	// Embeddable — можно ли открыть игру внутри iframe. Яндекс Игры
	// отдают X-Frame-Options: SAMEORIGIN, поэтому обычно false.
	Embeddable bool `json:"embeddable"`
}

// Source отдаёт свежий снимок каталога. Реализации обязаны уважать ctx.
type Source interface {
	Games(ctx context.Context) ([]Game, error)
	Name() string
}

// Catalog — потокобезопасный каталог: встроенный snapshot плюс опциональный
// внешний источник. Источник не вызывается под мьютексом: сначала загружаем
// снимок, потом атомарно подменяем.
type Catalog struct {
	mu         sync.RWMutex
	games      []Game
	byID       map[string]Game
	seedGames  []Game
	source     Source
	sourceName string

	refreshMu   sync.Mutex
	lastRefresh time.Time
	lastErr     error
}

// New загружает встроенный snapshot (internal/catalog/games.json).
func New() (*Catalog, error) {
	raw, err := gamesJSON.ReadFile("games.json")
	if err != nil {
		return nil, fmt.Errorf("read games.json: %w", err)
	}
	var games []Game
	if err := json.Unmarshal(raw, &games); err != nil {
		return nil, fmt.Errorf("parse games.json: %w", err)
	}
	return newCatalog(games)
}

func newCatalog(games []Game) (*Catalog, error) {
	byID, err := indexGames(games)
	if err != nil {
		return nil, err
	}
	return &Catalog{
		games:      games,
		byID:       byID,
		seedGames:  append([]Game(nil), games...),
		sourceName: "static",
	}, nil
}

func indexGames(games []Game) (map[string]Game, error) {
	if len(games) == 0 {
		return nil, fmt.Errorf("catalog is empty")
	}
	byID := make(map[string]Game, len(games))
	for _, game := range games {
		if game.ID == "" || game.Title == "" || game.LaunchURL == "" {
			return nil, fmt.Errorf("invalid game entry: %+v", game)
		}
		if _, exists := byID[game.ID]; exists {
			return nil, fmt.Errorf("duplicate game id %q", game.ID)
		}
		byID[game.ID] = game
	}
	return byID, nil
}

// Games возвращает копию текущего снимка; безопасно для конкурентных чтений.
func (c *Catalog) Games() []Game {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Game, len(c.games))
	copy(out, c.games)
	return out
}

// LoadSnapshot подставляет игры, сохранённые в БД при прошлом запуске.
// Ошибка парсинга не должна мешать старту: вызывающий решает, что делать.
func (c *Catalog) LoadSnapshot(games []Game) error {
	byID, err := indexGames(games)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	known := make(map[string]Game, len(c.byID)+len(byID))
	for id, game := range c.byID {
		known[id] = game
	}
	for id, game := range byID {
		known[id] = game
	}
	c.games = games
	c.byID = known
	return nil
}

// SnapshotJSON сериализует текущую витрину для сохранения в БД.
func (c *Catalog) SnapshotJSON() ([]byte, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return json.Marshal(c.games)
}

func (c *Catalog) Get(id string) (Game, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	game, ok := c.byID[id]
	return game, ok
}

func (c *Catalog) AddGame(game Game) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if game.ID == "" {
		game.ID = fmt.Sprintf("yg-%d", len(c.games)+1)
	}
	if game.Title == "" || game.LaunchURL == "" {
		return errors.New("название и ссылка на игру обязательны")
	}
	if _, exists := c.byID[game.ID]; exists {
		return fmt.Errorf("игра %s уже есть в каталоге", game.ID)
	}
	c.games = append(c.games, game)
	c.byID[game.ID] = game
	return nil
}

var (
	metaOgTitleRe  = regexp.MustCompile(`(?i)<meta\s+property=["']og:title["']\s+content=["']([^"']+)["']`)
	metaOgImageRe  = regexp.MustCompile(`(?i)<meta\s+property=["']og:image["']\s+content=["']([^"']+)["']`)
	metaOgDescRe   = regexp.MustCompile(`(?i)<meta\s+(?:property=["']og:description["']|name=["']description["'])\s+content=["']([^"']+)["']`)
	htmlTitleRe    = regexp.MustCompile(`(?i)<title>([^<]+)</title>`)
	numericAppIDRe = regexp.MustCompile(`\d+`)
	appSlugRe      = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

func isYandexHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if host == "yandex.ru" || host == "yandex.com" {
		return true
	}
	return strings.HasSuffix(host, ".yandex.ru") || strings.HasSuffix(host, ".yandex.com")
}

func cleanTitle(title string) string {
	title = html.UnescapeString(title)
	title = regexp.MustCompile(`(?i)\s*[-—|].*яндекс.*`).ReplaceAllString(title, "")
	title = regexp.MustCompile(`(?i)\s*[-—|].*играть.*`).ReplaceAllString(title, "")
	return strings.TrimSpace(title)
}

func fetchYandexMetadata(urlStr string) (title, image, desc string) {
	client := http.Client{
		Timeout: 4 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if !isYandexHost(req.URL.Hostname()) {
				return errors.New("redirect outside yandex.ru")
			}
			return nil
		},
	}
	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return "", "", ""
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", ""
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return "", "", ""
	}
	rawHTML := string(bodyBytes)

	if m := metaOgTitleRe.FindStringSubmatch(rawHTML); len(m) > 1 {
		title = cleanTitle(m[1])
	} else if m := htmlTitleRe.FindStringSubmatch(rawHTML); len(m) > 1 {
		title = cleanTitle(m[1])
	}

	if m := metaOgImageRe.FindStringSubmatch(rawHTML); len(m) > 1 {
		image = html.UnescapeString(m[1])
	}

	if m := metaOgDescRe.FindStringSubmatch(rawHTML); len(m) > 1 {
		desc = html.UnescapeString(strings.TrimSpace(m[1]))
	}

	return title, image, desc
}

// AddFromYandexURL преобразует ссылку или ID Яндекс Игры в новую запись каталога.
func (c *Catalog) AddFromYandexURL(urlOrAppID, userTitle string) (Game, error) {
	urlOrAppID = strings.TrimSpace(urlOrAppID)
	if urlOrAppID == "" {
		return Game{}, errors.New("ссылка или ID игры не может быть пустым")
	}
	if len(urlOrAppID) > 512 {
		return Game{}, errors.New("слишком длинная ссылка")
	}

	appSlug := urlOrAppID
	isURL := strings.HasPrefix(urlOrAppID, "http://") || strings.HasPrefix(urlOrAppID, "https://")
	if strings.Contains(urlOrAppID, "/") {
		parts := strings.Split(strings.TrimRight(urlOrAppID, "/"), "/")
		appSlug = parts[len(parts)-1]
	}
	if !isURL && !appSlugRe.MatchString(appSlug) {
		return Game{}, errors.New("некорректный ID или ссылка на игру")
	}

	numericID := numericAppIDRe.FindString(appSlug)
	if numericID == "" {
		numericID = appSlug
	}

	gameID := "yandex-" + numericID
	launchURL := urlOrAppID
	if !strings.HasPrefix(launchURL, "http://") && !strings.HasPrefix(launchURL, "https://") {
		launchURL = "https://yandex.ru/games/app/" + url.PathEscape(appSlug)
	}
	parsed, err := url.Parse(launchURL)
	if err != nil || !isYandexHost(parsed.Hostname()) {
		return Game{}, errors.New("разрешены только игры с yandex.ru")
	}

	// Если игра уже в каталоге, сразу отдаём
	if existing, ok := c.Get(gameID); ok {
		return existing, nil
	}

	metaTitle, metaImage, metaDesc := fetchYandexMetadata(launchURL)

	title := userTitle
	if title == "" {
		title = metaTitle
	}
	if title == "" {
		// Человекочитаемая замена из appSlug если нет заголовка
		slugClean := strings.ReplaceAll(appSlug, "-", " ")
		slugClean = numericAppIDRe.ReplaceAllString(slugClean, "")
		title = strings.TrimSpace(slugClean)
		if title == "" {
			title = "Яндекс Игра " + numericID
		} else {
			title = strings.Title(title)
		}
	}

	desc := metaDesc
	if desc == "" {
		desc = "Популярная браузерная игра из Яндекс Игр"
	}

	coverURL := metaImage
	if coverURL == "" {
		coverURL = "https://avatars.mds.yandex.net/get-games/" + numericID + "/m_1x1"
	}

	game := Game{
		ID:          gameID,
		Title:       title,
		Description: desc,
		Genres:      []string{"Яндекс Игры", "онлайн"},
		CoverURL:    coverURL,
		LaunchURL:   launchURL,
		Embeddable:  checkEmbeddable(context.Background(), &http.Client{Timeout: 5 * time.Second}, launchURL),
	}

	if err := c.AddGame(game); err != nil {
		if existing, ok := c.Get(gameID); ok {
			return existing, nil
		}
		return Game{}, err
	}
	return game, nil
}

// EnableSource включает внешний источник. До первого Refresh продолжает
// действовать встроенный snapshot, поэтому демо не зависит от сети.
func (c *Catalog) EnableSource(src Source) {
	if src == nil {
		return
	}
	c.mu.Lock()
	c.source = src
	c.sourceName = src.Name()
	c.mu.Unlock()
}

// Refresh загружает снимок из источника и атомарно подменяет каталог.
// При ошибке предыдущий снимок сохраняется.
func (c *Catalog) Refresh(ctx context.Context) error {
	c.mu.RLock()
	src := c.source
	c.mu.RUnlock()
	if src == nil {
		return nil
	}

	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()

	games, err := src.Games(ctx)
	if err != nil {
		c.mu.Lock()
		c.lastErr = err
		c.mu.Unlock()
		return err
	}
	byID, err := indexGames(games)
	if err != nil {
		c.mu.Lock()
		c.lastErr = err
		c.mu.Unlock()
		return err
	}

	c.mu.Lock()
	// byID — объединение всех когда-либо увиденных игр: активная комната
	// должна суметь дозапустить игру, даже если она выпала из топ-N
	// после очередного refresh. games остаётся текущей витриной.
	known := make(map[string]Game, len(c.byID)+len(byID))
	for id, game := range c.byID {
		known[id] = game
	}
	for id, game := range byID {
		known[id] = game
	}
	// Витрина = live-топ + встроенный seed. Так спарсенные игры и старый
	// каталог не исчезают, когда live-лента меняет состав.
	combined := make([]Game, 0, len(games)+len(c.seedGames))
	seen := make(map[string]struct{}, len(games)+len(c.seedGames))
	for _, game := range games {
		if _, ok := seen[game.ID]; ok {
			continue
		}
		seen[game.ID] = struct{}{}
		combined = append(combined, game)
	}
	for _, game := range c.seedGames {
		if _, ok := seen[game.ID]; ok {
			continue
		}
		seen[game.ID] = struct{}{}
		combined = append(combined, game)
	}
	c.games = combined
	c.byID = known
	c.lastRefresh = time.Now()
	c.lastErr = nil
	c.mu.Unlock()
	return nil
}

// Stats отдаёт состояние каталога для /api/healthz и логов.
func (c *Catalog) Stats() (games int, source string, lastRefresh time.Time, lastErr error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.games), c.sourceName, c.lastRefresh, c.lastErr
}
